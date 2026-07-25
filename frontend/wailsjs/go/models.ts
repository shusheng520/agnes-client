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
	    tokenExpiry: number;
	    apiBaseUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new SessionInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.userId = source["userId"];
	        this.username = source["username"];
	        this.email = source["email"];
	        this.tokenExpiry = source["tokenExpiry"];
	        this.apiBaseUrl = source["apiBaseUrl"];
	    }
	}

}

