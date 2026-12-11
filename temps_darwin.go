//go:build darwin

package main

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation
#include <CoreFoundation/CoreFoundation.h>
#include <IOKit/IOKitLib.h>
#include <IOKit/hidsystem/IOHIDEventSystemClient.h>
#include <stdlib.h>
#include <string.h>

typedef struct __IOHIDEvent *IOHIDEventRef;
typedef struct __IOHIDServiceClient *IOHIDServiceClientRef;

extern IOHIDEventSystemClientRef IOHIDEventSystemClientCreate(CFAllocatorRef allocator);
extern int IOHIDEventSystemClientSetMatching(IOHIDEventSystemClientRef client, CFDictionaryRef match);
extern CFArrayRef IOHIDEventSystemClientCopyServices(IOHIDEventSystemClientRef client);
extern CFTypeRef IOHIDServiceClientCopyProperty(IOHIDServiceClientRef service, CFStringRef key);
extern IOHIDEventRef IOHIDServiceClientCopyEvent(IOHIDServiceClientRef service, int64_t type, int32_t options, int64_t timestamp);
extern double IOHIDEventGetFloatValue(IOHIDEventRef event, int32_t field);

#define kIOHIDEventTypeTemperature 15
#define IOHIDEventFieldBase(type) ((type) << 16)
#define MAX_HID_SENSORS 128

typedef struct {
    char name[128];
    double tempC;
} RawHIDSensor;

typedef struct {
    int count;
    RawHIDSensor sensors[MAX_HID_SENSORS];
} RawHIDThermalList;

static RawHIDThermalList readHIDTemperatures(void) {
    RawHIDThermalList list;
    memset(&list, 0, sizeof(list));

    int page = 0xff00;
    int usage = 5;
    CFNumberRef pageNum = CFNumberCreate(kCFAllocatorDefault, kCFNumberIntType, &page);
    CFNumberRef usageNum = CFNumberCreate(kCFAllocatorDefault, kCFNumberIntType, &usage);
    if (!pageNum || !usageNum) {
        if (pageNum) CFRelease(pageNum);
        if (usageNum) CFRelease(usageNum);
        return list;
    }

    const void *keys[] = { CFSTR("PrimaryUsagePage"), CFSTR("PrimaryUsage") };
    const void *vals[] = { pageNum, usageNum };
    CFDictionaryRef match = CFDictionaryCreate(
        kCFAllocatorDefault, keys, vals, 2,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks
    );
    CFRelease(pageNum);
    CFRelease(usageNum);
    if (!match) {
        return list;
    }

    IOHIDEventSystemClientRef client = IOHIDEventSystemClientCreate(kCFAllocatorDefault);
    if (!client) {
        CFRelease(match);
        return list;
    }

    IOHIDEventSystemClientSetMatching(client, match);
    CFArrayRef services = IOHIDEventSystemClientCopyServices(client);
    if (services) {
        CFIndex count = CFArrayGetCount(services);
        for (CFIndex i = 0; i < count && list.count < MAX_HID_SENSORS; i++) {
            IOHIDServiceClientRef sc = (IOHIDServiceClientRef)CFArrayGetValueAtIndex(services, i);
            if (!sc) continue;

            IOHIDEventRef ev = IOHIDServiceClientCopyEvent(sc, kIOHIDEventTypeTemperature, 0, 0);
            if (!ev) continue;

            double temp = IOHIDEventGetFloatValue(ev, IOHIDEventFieldBase(kIOHIDEventTypeTemperature));
            CFRelease(ev);

            CFTypeRef nameRef = IOHIDServiceClientCopyProperty(sc, CFSTR("Product"));
            char nameBuf[128];
            strncpy(nameBuf, "Sensor", sizeof(nameBuf) - 1);
            nameBuf[sizeof(nameBuf) - 1] = '\0';

            if (nameRef) {
                if (CFGetTypeID(nameRef) == CFStringGetTypeID()) {
                    CFStringGetCString((CFStringRef)nameRef, nameBuf, sizeof(nameBuf), kCFStringEncodingUTF8);
                }
                CFRelease(nameRef);
            }

            strncpy(list.sensors[list.count].name, nameBuf, sizeof(list.sensors[list.count].name) - 1);
            list.sensors[list.count].name[sizeof(list.sensors[list.count].name) - 1] = '\0';
            list.sensors[list.count].tempC = temp;
            list.count++;
        }
        CFRelease(services);
    }

    CFRelease(client);
    CFRelease(match);
    return list;
}

static double readBatteryFallbackTempC(void) {
    io_service_t service = IOServiceGetMatchingService(0, IOServiceMatching("AppleSmartBattery"));
    if (service == IO_OBJECT_NULL) {
        return -1.0;
    }
    CFTypeRef val = IORegistryEntryCreateCFProperty(service, CFSTR("Temperature"), kCFAllocatorDefault, 0);
    IOObjectRelease(service);
    if (!val) {
        return -1.0;
    }
    double tempC = -1.0;
    if (CFGetTypeID(val) == CFNumberGetTypeID()) {
        int64_t raw = 0;
        if (CFNumberGetValue((CFNumberRef)val, kCFNumberSInt64Type, &raw) && raw > 0) {
            // AppleSmartBattery Temperature is reported in centi-Celsius (e.g. 2980 = 29.8 C)
            // or occasionally deci-Kelvin (> 20000).
            if (raw > 20000) {
                tempC = (double)raw / 100.0 - 273.15;
            } else {
                tempC = (double)raw / 100.0;
            }
        }
    }
    CFRelease(val);
    return tempC;
}
*/
import "C"
import (
	"math"
	"sort"
	"strings"
)

type sensorBucket struct {
	sum   float64
	count int
}

// GetThermalInfo reads Apple Silicon / macOS thermal sensors via IOHIDEventSystemClient
// without requiring admin privileges, sudo, or Accessibility permissions.
func GetThermalInfo() []TemperatureStat {
	raw := C.readHIDTemperatures()

	buckets := map[string]*sensorBucket{}
	addSample := func(group string, temp float64) {
		b, ok := buckets[group]
		if !ok {
			b = &sensorBucket{}
			buckets[group] = b
		}
		b.sum += temp
		b.count++
	}

	hasDedicatedGPU := false
	type reading struct {
		name  string
		tempC float64
	}
	var valid []reading

	for i := 0; i < int(raw.count); i++ {
		name := strings.TrimSpace(C.GoString(&raw.sensors[i].name[0]))
		temp := float64(raw.sensors[i].tempC)

		// Filter invalid values and calibration reference constants (*tcal*)
		if math.IsNaN(temp) || math.IsInf(temp, 0) || temp <= 0.5 || temp >= 140.0 {
			continue
		}
		lower := strings.ToLower(name)
		if strings.Contains(lower, "tcal") {
			continue
		}
		if strings.Contains(lower, "gpu") {
			hasDedicatedGPU = true
		}
		valid = append(valid, reading{name: name, tempC: temp})
	}

	matchedAnyGroup := false
	for _, r := range valid {
		lower := strings.ToLower(r.name)
		switch {
		case strings.Contains(lower, "gpu"):
			addSample("GPU", r.tempC)
			matchedAnyGroup = true
		case strings.Contains(lower, "tdie") ||
			strings.Contains(lower, "eacc") ||
			strings.Contains(lower, "pacc") ||
			strings.Contains(lower, "cpu"):
			if hasDedicatedGPU {
				addSample("CPU", r.tempC)
			} else {
				addSample("CPU / GPU", r.tempC)
			}
			matchedAnyGroup = true
		case strings.Contains(lower, "battery"):
			addSample("Ambient / Battery", r.tempC)
			matchedAnyGroup = true
		case strings.Contains(lower, "nand") || strings.Contains(lower, "ssd"):
			addSample("SSD / Storage", r.tempC)
			matchedAnyGroup = true
		case strings.Contains(lower, "charger"):
			addSample("Charger / Power", r.tempC)
			matchedAnyGroup = true
		case strings.Contains(lower, "tdev") ||
			strings.Contains(lower, "pmu") ||
			strings.Contains(lower, "soc") ||
			strings.Contains(lower, "mtr"):
			addSample("System / Memory", r.tempC)
			matchedAnyGroup = true
		}
	}

	// Fallback: if sensors exist but didn't match known Apple Silicon patterns, group by name
	if !matchedAnyGroup && len(valid) > 0 {
		for _, r := range valid {
			addSample(r.name, r.tempC)
		}
	}

	// Fallback for Intel/older Macs without IOHID thermal services
	if len(buckets) == 0 {
		if battTemp := float64(C.readBatteryFallbackTempC()); battTemp > 0.5 && battTemp < 100.0 {
			addSample("Ambient / Battery", battTemp)
		}
	}

	stats := make([]TemperatureStat, 0, len(buckets))
	for name, b := range buckets {
		if b.count == 0 {
			continue
		}
		avg := b.sum / float64(b.count)
		stats = append(stats, TemperatureStat{
			Name:        name,
			TempCelsius: avg,
			State:       classifyTempState(avg),
		})
	}

	// Sort by temperature descending (same as Windows Ampere)
	sort.Slice(stats, func(i, j int) bool {
		if stats[i].TempCelsius == stats[j].TempCelsius {
			return stats[i].Name < stats[j].Name
		}
		return stats[i].TempCelsius > stats[j].TempCelsius
	})

	return stats
}
