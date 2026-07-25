export namespace diagnostics {
	
	export class CheckResult {
	    name: string;
	    status: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new CheckResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.status = source["status"];
	        this.message = source["message"];
	    }
	}
	export class ProbeResult {
	    model: string;
	    status: string;
	    latency: string;
	    response: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new ProbeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.model = source["model"];
	        this.status = source["status"];
	        this.latency = source["latency"];
	        this.response = source["response"];
	        this.error = source["error"];
	    }
	}

}

export namespace logger {
	
	export class Entry {
	    time: string;
	    level: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.level = source["level"];
	        this.message = source["message"];
	    }
	}

}

export namespace main {
	
	export class ModelInfo {
	    id: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new ModelInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.description = source["description"];
	    }
	}
	export class SessionInfo {
	    userId: string;
	    username: string;
	    email: string;
	    apiBaseUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new SessionInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.userId = source["userId"];
	        this.username = source["username"];
	        this.email = source["email"];
	        this.apiBaseUrl = source["apiBaseUrl"];
	    }
	}

}

export namespace settings {
	
	export class Settings {
	    customAgnesPath: string;
	    proxyEnabled: boolean;
	    proxyPort: number;
	    theme: string;
	    language: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.customAgnesPath = source["customAgnesPath"];
	        this.proxyEnabled = source["proxyEnabled"];
	        this.proxyPort = source["proxyPort"];
	        this.theme = source["theme"];
	        this.language = source["language"];
	    }
	}

}

