export namespace main {
	
	export class BatteryStats {
	    chargeRate: number;
	    voltage: number;
	    powerState: string;
	    currentLevel: number;
	    fullCapacity: number;
	    timeRemainingMin: number;
	    isBatteryPresent: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BatteryStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.chargeRate = source["chargeRate"];
	        this.voltage = source["voltage"];
	        this.powerState = source["powerState"];
	        this.currentLevel = source["currentLevel"];
	        this.fullCapacity = source["fullCapacity"];
	        this.timeRemainingMin = source["timeRemainingMin"];
	        this.isBatteryPresent = source["isBatteryPresent"];
	    }
	}
	export class TemperatureStat {
	    name: string;
	    tempCelsius: number;
	    state: string;
	
	    static createFrom(source: any = {}) {
	        return new TemperatureStat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.tempCelsius = source["tempCelsius"];
	        this.state = source["state"];
	    }
	}
	export class ProcessPowerStat {
	    pid: number;
	    name: string;
	    powerMW: number;
	    energyShare: number;
	    cpuPercent: number;
	    memoryMB: number;

	    static createFrom(source: any = {}) {
	        return new ProcessPowerStat(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.name = source["name"];
	        this.powerMW = source["powerMW"];
	        this.energyShare = source["energyShare"];
	        this.cpuPercent = source["cpuPercent"];
	        this.memoryMB = source["memoryMB"];
	    }
	}

}

