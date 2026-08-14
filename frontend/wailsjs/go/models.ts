export namespace main {
	
	export class AppConfig {
	    host: string;
	    port: number;
	    mode: string;
	    chunkSize: number;
	    delayMs: number;
	    splitOffset: number;
	    fakePacket: boolean;
	    dohUrl: string;
	    enableDoh: boolean;
	    autoProxy: boolean;
	    autoStart: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AppConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.host = source["host"];
	        this.port = source["port"];
	        this.mode = source["mode"];
	        this.chunkSize = source["chunkSize"];
	        this.delayMs = source["delayMs"];
	        this.splitOffset = source["splitOffset"];
	        this.fakePacket = source["fakePacket"];
	        this.dohUrl = source["dohUrl"];
	        this.enableDoh = source["enableDoh"];
	        this.autoProxy = source["autoProxy"];
	        this.autoStart = source["autoStart"];
	    }
	}
	export class AppStatus {
	    isRunning: boolean;
	    host: string;
	    port: number;
	    mode: string;
	    dohUrl: string;
	    enableDoh: boolean;
	    autoProxy: boolean;
	    // Go type: time
	    startedAt: any;
	    uptimeSec: number;
	
	    static createFrom(source: any = {}) {
	        return new AppStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.isRunning = source["isRunning"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.mode = source["mode"];
	        this.dohUrl = source["dohUrl"];
	        this.enableDoh = source["enableDoh"];
	        this.autoProxy = source["autoProxy"];
	        this.startedAt = this.convertValues(source["startedAt"], null);
	        this.uptimeSec = source["uptimeSec"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LogEntry {
	    timestamp: string;
	    type: string;
	    target: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new LogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = source["timestamp"];
	        this.type = source["type"];
	        this.target = source["target"];
	        this.message = source["message"];
	    }
	}

}

export namespace proxy {
	
	export class Stats {
	    totalRequests: number;
	    bypassedTLS: number;
	    bypassedHTTP: number;
	    activeConnections: number;
	    // Go type: time
	    lastActivity: any;
	
	    static createFrom(source: any = {}) {
	        return new Stats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalRequests = source["totalRequests"];
	        this.bypassedTLS = source["bypassedTLS"];
	        this.bypassedHTTP = source["bypassedHTTP"];
	        this.activeConnections = source["activeConnections"];
	        this.lastActivity = this.convertValues(source["lastActivity"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

