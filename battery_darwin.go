//go:build darwin

package main

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation -framework UniformTypeIdentifiers
#include <CoreFoundation/CoreFoundation.h>
#include <IOKit/IOKitLib.h>
#include <stdint.h>
#include <string.h>

typedef struct {
    int present;
    int installed;
    int isCharging;
    int externalConnected;
    int fullyCharged;
    int64_t currentCapacity;
    int64_t maxCapacity;
    int64_t rawCurrentCapacity;
    int64_t rawMaxCapacity;
    int64_t designCapacity;
    int64_t voltageMV;
    int64_t amperageMA;
    int64_t instantAmperageMA;
    int64_t batteryPowerMW;
    int hasBatteryPower;
    int64_t timeRemaining;
    int64_t avgTimeToEmpty;
    int64_t avgTimeToFull;
    int64_t temperatureRaw;
} RawMacBattery;

typedef struct {
    int ok;
    int hasPPBR;
    double ppbrW;    // Real-time battery power rail (W)
    int hasPDTR;
    double pdtrW;    // Real-time DC-in adapter power (W)
    int hasVBat;
    double vbatV;    // Real-time battery voltage (V)
    int hasB0AV;
    int32_t b0avMV;  // Real-time SBS battery voltage (mV)
    int hasB0AC;
    int32_t b0acMA;  // Real-time SBS signed battery current (mA: +charging, -discharging)
    int hasB0TE;
    int32_t b0teMin; // Real-time time to empty (min, 65535 = N/A)
    int hasB0TF;
    int32_t b0tfMin; // Real-time time to full (min, 65535 = N/A)
} RawSMCBattery;

// AppleSMC kernel struct (standard macOS read-only SMC interface, no sudo needed)
typedef struct {
    char major;
    char minor;
    char build;
    char reserved[1];
    uint16_t release;
} SMCKeyData_vers_t;

typedef struct {
    uint16_t version;
    uint16_t length;
    uint32_t cpuPLimit;
    uint32_t gpuPLimit;
    uint32_t memPLimit;
} SMCKeyData_pLimitData_t;

typedef struct {
    uint32_t dataSize;
    uint32_t dataType;
    char dataAttributes;
} SMCKeyData_keyInfo_t;

typedef char SMCBytes_t[32];

typedef struct {
    uint32_t key;
    SMCKeyData_vers_t vers;
    SMCKeyData_pLimitData_t pLimitData;
    SMCKeyData_keyInfo_t keyInfo;
    char result;
    char status;
    char data8;
    uint32_t data32;
    SMCBytes_t bytes;
} SMCKeyData_t;

static uint32_t smcFourCC(const char *s) {
    return ((uint32_t)(unsigned char)s[0] << 24) |
           ((uint32_t)(unsigned char)s[1] << 16) |
           ((uint32_t)(unsigned char)s[2] << 8)  |
           ((uint32_t)(unsigned char)s[3]);
}

static int smcCall(io_connect_t conn, SMCKeyData_t *in, SMCKeyData_t *out) {
    size_t sz = sizeof(SMCKeyData_t);
    return IOConnectCallStructMethod(conn, 2, in, sz, out, &sz);
}

static int smcReadRaw(io_connect_t conn, const char *keyStr, SMCKeyData_t *out) {
    SMCKeyData_t in;
    memset(&in, 0, sizeof(in));
    memset(out, 0, sizeof(*out));
    in.key = smcFourCC(keyStr);
    in.data8 = 9; // kSMCGetKeyInfo
    if (smcCall(conn, &in, out) != KERN_SUCCESS || out->result != 0) {
        return -1;
    }
    uint32_t dtype = out->keyInfo.dataType;
    uint32_t dsize = out->keyInfo.dataSize;
    in.keyInfo.dataSize = dsize;
    in.data8 = 5; // kSMCReadKey
    if (smcCall(conn, &in, out) != KERN_SUCCESS || out->result != 0) {
        return -2;
    }
    out->keyInfo.dataType = dtype;
    out->keyInfo.dataSize = dsize;
    return 0;
}

static int smcDecodeDouble(const SMCKeyData_t *out, double *val) {
    uint32_t dt = out->keyInfo.dataType;
    uint32_t sz = out->keyInfo.dataSize;
    if (dt == smcFourCC("flt ") && sz == 4) {
        float f = 0;
        memcpy(&f, out->bytes, 4);
        *val = (double)f;
        return 1;
    }
    if (dt == smcFourCC("sp78") && sz == 2) {
        int16_t v = ((int16_t)(signed char)out->bytes[0] << 8) | (unsigned char)out->bytes[1];
        *val = (double)v / 256.0;
        return 1;
    }
    if (dt == smcFourCC("si16") && sz == 2) {
#if defined(__arm64__) || defined(__aarch64__)
        int16_t v = 0;
        memcpy(&v, out->bytes, 2);
#else
        int16_t v = ((int16_t)(signed char)out->bytes[0] << 8) | (unsigned char)out->bytes[1];
#endif
        *val = (double)v;
        return 1;
    }
    if (dt == smcFourCC("ui16") && sz == 2) {
#if defined(__arm64__) || defined(__aarch64__)
        uint16_t v = 0;
        memcpy(&v, out->bytes, 2);
#else
        uint16_t v = ((uint16_t)(unsigned char)out->bytes[0] << 8) | (unsigned char)out->bytes[1];
#endif
        *val = (double)v;
        return 1;
    }
    return 0;
}

static RawSMCBattery readSMCBattery(void) {
    RawSMCBattery r;
    memset(&r, 0, sizeof(r));

    io_service_t svc = IOServiceGetMatchingService(0, IOServiceMatching("AppleSMC"));
    if (svc == IO_OBJECT_NULL) {
        return r;
    }

    io_connect_t conn = 0;
    kern_return_t kr = IOServiceOpen(svc, mach_task_self(), 0, &conn);
    IOObjectRelease(svc);
    if (kr != KERN_SUCCESS || conn == 0) {
        return r;
    }

    r.ok = 1;
    SMCKeyData_t out;
    double v = 0;

    if (smcReadRaw(conn, "PPBR", &out) == 0 && smcDecodeDouble(&out, &v)) {
        r.hasPPBR = 1;
        r.ppbrW = v;
    }
    if (smcReadRaw(conn, "PDTR", &out) == 0 && smcDecodeDouble(&out, &v)) {
        r.hasPDTR = 1;
        r.pdtrW = v;
    }
    if (smcReadRaw(conn, "VBat", &out) == 0 && smcDecodeDouble(&out, &v)) {
        r.hasVBat = 1;
        r.vbatV = v;
    }
    if (smcReadRaw(conn, "B0AV", &out) == 0 && smcDecodeDouble(&out, &v)) {
        r.hasB0AV = 1;
        r.b0avMV = (int32_t)v;
    }
    if (smcReadRaw(conn, "B0AC", &out) == 0 && smcDecodeDouble(&out, &v)) {
        r.hasB0AC = 1;
        r.b0acMA = (int32_t)v;
    }
    if (smcReadRaw(conn, "B0TE", &out) == 0 && smcDecodeDouble(&out, &v)) {
        r.hasB0TE = 1;
        r.b0teMin = (int32_t)v;
    }
    if (smcReadRaw(conn, "B0TF", &out) == 0 && smcDecodeDouble(&out, &v)) {
        r.hasB0TF = 1;
        r.b0tfMin = (int32_t)v;
    }

    IOServiceClose(conn);
    return r;
}

static int dictGetBool(CFDictionaryRef dict, CFStringRef key, int *out) {
    if (!dict) return 0;
    CFTypeRef val = CFDictionaryGetValue(dict, key);
    if (!val || CFGetTypeID(val) != CFBooleanGetTypeID()) return 0;
    *out = CFBooleanGetValue((CFBooleanRef)val) ? 1 : 0;
    return 1;
}

static int dictGetInt64(CFDictionaryRef dict, CFStringRef key, int64_t *out) {
    if (!dict) return 0;
    CFTypeRef val = CFDictionaryGetValue(dict, key);
    if (!val || CFGetTypeID(val) != CFNumberGetTypeID()) return 0;
    int64_t num = 0;
    if (!CFNumberGetValue((CFNumberRef)val, kCFNumberSInt64Type, &num)) {
        return 0;
    }
    *out = num;
    return 1;
}

static CFDictionaryRef dictGetDict(CFDictionaryRef dict, CFStringRef key) {
    if (!dict) return NULL;
    CFTypeRef val = CFDictionaryGetValue(dict, key);
    if (!val || CFGetTypeID(val) != CFDictionaryGetTypeID()) return NULL;
    return (CFDictionaryRef)val;
}

static RawMacBattery readMacBattery(void) {
    RawMacBattery b;
    memset(&b, 0, sizeof(b));
    b.timeRemaining = -1;
    b.avgTimeToEmpty = -1;
    b.avgTimeToFull = -1;

    io_service_t service = IOServiceGetMatchingService(0, IOServiceMatching("AppleSmartBattery"));
    if (service == IO_OBJECT_NULL) {
        return b;
    }

    CFMutableDictionaryRef props = NULL;
    kern_return_t kr = IORegistryEntryCreateCFProperties(service, &props, kCFAllocatorDefault, 0);
    IOObjectRelease(service);
    if (kr != KERN_SUCCESS || !props) {
        return b;
    }

    b.present = 1;
    if (!dictGetBool(props, CFSTR("BatteryInstalled"), &b.installed)) {
        b.installed = 1;
    }
    dictGetBool(props, CFSTR("IsCharging"), &b.isCharging);
    dictGetBool(props, CFSTR("ExternalConnected"), &b.externalConnected);
    dictGetBool(props, CFSTR("FullyCharged"), &b.fullyCharged);

    dictGetInt64(props, CFSTR("CurrentCapacity"), &b.currentCapacity);
    dictGetInt64(props, CFSTR("MaxCapacity"), &b.maxCapacity);

    if (!dictGetInt64(props, CFSTR("Voltage"), &b.voltageMV)) {
        dictGetInt64(props, CFSTR("AppleRawBatteryVoltage"), &b.voltageMV);
    }

    dictGetInt64(props, CFSTR("Amperage"), &b.amperageMA);
    dictGetInt64(props, CFSTR("InstantAmperage"), &b.instantAmperageMA);

    dictGetInt64(props, CFSTR("TimeRemaining"), &b.timeRemaining);
    dictGetInt64(props, CFSTR("AvgTimeToEmpty"), &b.avgTimeToEmpty);
    dictGetInt64(props, CFSTR("AvgTimeToFull"), &b.avgTimeToFull);
    dictGetInt64(props, CFSTR("Temperature"), &b.temperatureRaw);

    dictGetInt64(props, CFSTR("AppleRawCurrentCapacity"), &b.rawCurrentCapacity);
    dictGetInt64(props, CFSTR("AppleRawMaxCapacity"), &b.rawMaxCapacity);
    dictGetInt64(props, CFSTR("DesignCapacity"), &b.designCapacity);

    CFDictionaryRef battData = dictGetDict(props, CFSTR("BatteryData"));
    if (battData) {
        int64_t v = 0;
        if (b.rawCurrentCapacity == 0) {
            if (dictGetInt64(battData, CFSTR("AppleRawCurrentCapacity"), &v) && v > 0) {
                b.rawCurrentCapacity = v;
            } else if (dictGetInt64(battData, CFSTR("RemainingCapacity"), &v) && v > 0) {
                b.rawCurrentCapacity = v;
            }
        }
        if (b.rawMaxCapacity == 0) {
            if (dictGetInt64(battData, CFSTR("AppleRawMaxCapacity"), &v) && v > 0) {
                b.rawMaxCapacity = v;
            } else if (dictGetInt64(battData, CFSTR("FullChargeCapacity"), &v) && v > 0) {
                b.rawMaxCapacity = v;
            } else if (dictGetInt64(battData, CFSTR("NominalChargeCapacity"), &v) && v > 0) {
                b.rawMaxCapacity = v;
            }
        }
        if (b.designCapacity == 0) {
            dictGetInt64(battData, CFSTR("DesignCapacity"), &b.designCapacity);
        }
        if (dictGetInt64(battData, CFSTR("BatteryPower"), &v)) {
            b.batteryPowerMW = v;
            b.hasBatteryPower = 1;
        }
    }

    if (!b.hasBatteryPower) {
        CFDictionaryRef telem = dictGetDict(props, CFSTR("PowerTelemetryData"));
        int64_t v = 0;
        if (telem && dictGetInt64(telem, CFSTR("BatteryPower"), &v)) {
            b.batteryPowerMW = v;
            b.hasBatteryPower = 1;
        }
    }

    CFRelease(props);
    return b;
}
*/
import "C"
import "math"

func validMacMinutes(v int64) bool {
	return v > 0 && v < 65535
}

// GetBatteryInfo combines live 1-second AppleSMC telemetry (power, voltage, current, time remaining)
// with AppleSmartBattery IOKit metadata (level, capacity, presence) — no admin, sudo, or Accessibility required.
func GetBatteryInfo() BatteryStats {
	stats := BatteryStats{
		IsBatteryPresent: false,
		PowerState:       "Unknown",
		TimeRemainingMin: -1,
	}

	raw := C.readMacBattery()
	if raw.present == 0 || raw.installed == 0 {
		return stats
	}

	smc := C.readSMCBattery()
	stats.IsBatteryPresent = true

	// Voltage (V): prefer real-time 1-second SMC reading (B0AV / VBat), fall back to AppleSmartBattery
	voltageV := float64(raw.voltageMV) / 1000.0
	if smc.ok != 0 {
		if smc.hasB0AV != 0 && smc.b0avMV > 1000 && smc.b0avMV < 30000 {
			voltageV = float64(smc.b0avMV) / 1000.0
		} else if smc.hasVBat != 0 && smc.vbatV > 1.0 && smc.vbatV < 30.0 {
			voltageV = float64(smc.vbatV)
		}
	}
	if voltageV > 0 {
		stats.Voltage = voltageV
	}

	// Battery level (%)
	if raw.maxCapacity == 100 {
		stats.CurrentLevel = int(raw.currentCapacity)
	} else if raw.maxCapacity > 0 {
		stats.CurrentLevel = int(math.Round(float64(raw.currentCapacity) / float64(raw.maxCapacity) * 100.0))
	} else if raw.rawMaxCapacity > 0 {
		stats.CurrentLevel = int(math.Round(float64(raw.rawCurrentCapacity) / float64(raw.rawMaxCapacity) * 100.0))
	}
	if stats.CurrentLevel < 0 {
		stats.CurrentLevel = 0
	} else if stats.CurrentLevel > 100 {
		stats.CurrentLevel = 100
	}

	// Nominal pack voltage for mAh -> mWh conversion so Full Capacity doesn't jitter with load sag.
	// 1S Li-ion packs (~3.0-5.2V) are ~3.85V nominal; 3S packs (~9.5-13.5V) are ~11.4V nominal.
	nominalV := voltageV
	if voltageV > 2.5 {
		cells := math.Round(voltageV / 3.85)
		if cells < 1 {
			cells = 1
		}
		if cells == 1 {
			nominalV = 3.85
		} else {
			nominalV = cells * 3.80
		}
	}

	// Full Capacity (mWh)
	fullMAh := int64(raw.rawMaxCapacity)
	if fullMAh <= 0 {
		fullMAh = int64(raw.designCapacity)
	}
	if fullMAh <= 0 && raw.maxCapacity > 100 {
		fullMAh = int64(raw.maxCapacity)
	}
	if fullMAh > 0 && nominalV > 0 {
		stats.FullCapacity = int(math.Round(float64(fullMAh) * nominalV))
	}

	remMAh := int64(raw.rawCurrentCapacity)
	if remMAh <= 0 && fullMAh > 0 {
		remMAh = int64(math.Round(float64(fullMAh) * float64(stats.CurrentLevel) / 100.0))
	}
	remMWh := float64(remMAh) * nominalV

	// Real-time 1-second power rate (mW) and power state via AppleSMC first, falling back to AppleSmartBattery
	usedSMC := false
	if smc.ok != 0 && (smc.hasB0AC != 0 || smc.hasPPBR != 0) {
		liveVoltMV := float64(raw.voltageMV)
		if smc.hasB0AV != 0 && smc.b0avMV > 1000 {
			liveVoltMV = float64(smc.b0avMV)
		} else if smc.hasVBat != 0 && smc.vbatV > 1.0 {
			liveVoltMV = float64(smc.vbatV) * 1000.0
		}

		b0ac := int64(smc.b0acMA)
		ppbrW := float64(smc.ppbrW)
		pdtrW := float64(smc.pdtrW)
		dcConnected := (smc.hasPDTR != 0 && pdtrW > 0.1) || raw.externalConnected != 0

		if smc.hasB0AC != 0 && b0ac > 20 {
			// Actively charging (live SBS current > +20 mA)
			stats.PowerState = "Charging"
			if liveVoltMV > 0 {
				stats.ChargeRate = int(math.Round(liveVoltMV * float64(b0ac) / 1000.0))
			}
			usedSMC = true
		} else if (smc.hasB0AC != 0 && b0ac < -20) || (!dcConnected && smc.hasPPBR != 0 && ppbrW > 0.05) {
			// Actively discharging — prefer smooth 1s PMU rail power (PPBR) if valid, else live V*I
			stats.PowerState = "Discharging"
			if smc.hasPPBR != 0 && ppbrW > 0.05 && ppbrW < 250.0 {
				stats.ChargeRate = -int(math.Round(ppbrW * 1000.0))
			} else if smc.hasB0AC != 0 && liveVoltMV > 0 {
				stats.ChargeRate = -int(math.Round(liveVoltMV * float64(-b0ac) / 1000.0))
			}
			usedSMC = true
		} else if dcConnected {
			// On AC power with negligible battery current (idle / fully charged / hold)
			stats.PowerState = "AC Plugged In"
			stats.ChargeRate = 0
			usedSMC = true
		}
	}

	if !usedSMC {
		// Fallback to AppleSmartBattery IOKit properties
		var rateMW int64
		if raw.voltageMV > 0 && raw.instantAmperageMA != 0 {
			rateMW = int64(math.Round(float64(raw.voltageMV) * float64(raw.instantAmperageMA) / 1000.0))
		} else if raw.hasBatteryPower != 0 && raw.batteryPowerMW != 0 {
			rateMW = int64(raw.batteryPowerMW)
		} else if raw.voltageMV > 0 && raw.amperageMA != 0 {
			rateMW = int64(math.Round(float64(raw.voltageMV) * float64(raw.amperageMA) / 1000.0))
		}

		absFallback := rateMW
		if absFallback < 0 {
			absFallback = -absFallback
		}

		if raw.isCharging != 0 {
			stats.PowerState = "Charging"
			stats.ChargeRate = int(absFallback)
		} else if raw.externalConnected == 0 {
			stats.PowerState = "Discharging"
			stats.ChargeRate = -int(absFallback)
		} else if rateMW < -100 {
			stats.PowerState = "Discharging"
			stats.ChargeRate = -int(absFallback)
		} else {
			stats.PowerState = "AC Plugged In"
			if raw.fullyCharged != 0 || absFallback < 100 {
				stats.ChargeRate = 0
			} else {
				stats.ChargeRate = int(rateMW)
			}
		}
	}

	absRate := stats.ChargeRate
	if absRate < 0 {
		absRate = -absRate
	}

	// Time remaining (minutes): prefer live SMC B0TF/B0TE, fall back to AppleSmartBattery or computed estimate
	switch stats.PowerState {
	case "Charging":
		if smc.ok != 0 && smc.hasB0TF != 0 && validMacMinutes(int64(smc.b0tfMin)) {
			stats.TimeRemainingMin = int(smc.b0tfMin)
		} else if validMacMinutes(int64(raw.avgTimeToFull)) {
			stats.TimeRemainingMin = int(raw.avgTimeToFull)
		} else if validMacMinutes(int64(raw.timeRemaining)) {
			stats.TimeRemainingMin = int(raw.timeRemaining)
		} else if absRate > 0 && float64(stats.FullCapacity) > remMWh {
			hours := (float64(stats.FullCapacity) - remMWh) / float64(absRate)
			stats.TimeRemainingMin = int(math.Round(hours * 60.0))
		}
	case "Discharging":
		if smc.ok != 0 && smc.hasB0TE != 0 && validMacMinutes(int64(smc.b0teMin)) {
			stats.TimeRemainingMin = int(smc.b0teMin)
		} else if validMacMinutes(int64(raw.avgTimeToEmpty)) {
			stats.TimeRemainingMin = int(raw.avgTimeToEmpty)
		} else if validMacMinutes(int64(raw.timeRemaining)) {
			stats.TimeRemainingMin = int(raw.timeRemaining)
		} else if absRate > 0 && remMWh > 0 {
			hours := remMWh / float64(absRate)
			stats.TimeRemainingMin = int(math.Round(hours * 60.0))
		}
	default:
		stats.TimeRemainingMin = -1
	}

	return stats
}
