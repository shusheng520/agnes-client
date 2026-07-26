export namespace api {
	
	export class CreditsInfo {
	    level: number;
	    level_name: string;
	    total_balance: number;
	    time_sensitive_balance: number;
	    permanent_balance: number;
	    daily_free_credits: number;
	    subscription_credits: number;
	    effect_quota_balance: number;
	    daily_effect_quota: number;
	    current_period_start: number;
	    current_period_end: number;
	    duration: number;
	    cancel_at_period_end: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CreditsInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.level = source["level"];
	        this.level_name = source["level_name"];
	        this.total_balance = source["total_balance"];
	        this.time_sensitive_balance = source["time_sensitive_balance"];
	        this.permanent_balance = source["permanent_balance"];
	        this.daily_free_credits = source["daily_free_credits"];
	        this.subscription_credits = source["subscription_credits"];
	        this.effect_quota_balance = source["effect_quota_balance"];
	        this.daily_effect_quota = source["daily_effect_quota"];
	        this.current_period_start = source["current_period_start"];
	        this.current_period_end = source["current_period_end"];
	        this.duration = source["duration"];
	        this.cancel_at_period_end = source["cancel_at_period_end"];
	    }
	}
	export class UsageInfo {
	    source: string;
	    raw: string;
	    endpoint: string;
	
	    static createFrom(source: any = {}) {
	        return new UsageInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.raw = source["raw"];
	        this.endpoint = source["endpoint"];
	    }
	}

}

export namespace conversation {
	
	export class ImageAttachment {
	    id: string;
	    dataUrl: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new ImageAttachment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.dataUrl = source["dataUrl"];
	        this.name = source["name"];
	    }
	}
	export class Message {
	    role: string;
	    content: string;
	    images?: ImageAttachment[];
	
	    static createFrom(source: any = {}) {
	        return new Message(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.role = source["role"];
	        this.content = source["content"];
	        this.images = this.convertValues(source["images"], ImageAttachment);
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
	export class Conversation {
	    id: string;
	    title: string;
	    messages: Message[];
	    pinned: boolean;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new Conversation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.messages = this.convertValues(source["messages"], Message);
	        this.pinned = source["pinned"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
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
	
	export class AccountCredits {
	    userId: string;
	    username: string;
	    email: string;
	    active: boolean;
	    credits?: api.CreditsInfo;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountCredits(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.userId = source["userId"];
	        this.username = source["username"];
	        this.email = source["email"];
	        this.active = source["active"];
	        this.credits = this.convertValues(source["credits"], api.CreditsInfo);
	        this.error = source["error"];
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
	export class AgnesCredentialInfo {
	    hasAgnesKey: boolean;
	    agnesApiKey?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new AgnesCredentialInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hasAgnesKey = source["hasAgnesKey"];
	        this.agnesApiKey = source["agnesApiKey"];
	        this.error = source["error"];
	    }
	}
	export class AuthStatus {
	    loggedIn: boolean;
	    username?: string;
	    email?: string;
	    userId?: string;
	
	    static createFrom(source: any = {}) {
	        return new AuthStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.loggedIn = source["loggedIn"];
	        this.username = source["username"];
	        this.email = source["email"];
	        this.userId = source["userId"];
	    }
	}
	export class AutoSwitchStatus {
	    enabled: boolean;
	    threshold: number;
	    currentUserId: string;
	    currentIndex: number;
	    totalAccounts: number;
	    exhausted: boolean;
	    pollStopped: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AutoSwitchStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.threshold = source["threshold"];
	        this.currentUserId = source["currentUserId"];
	        this.currentIndex = source["currentIndex"];
	        this.totalAccounts = source["totalAccounts"];
	        this.exhausted = source["exhausted"];
	        this.pollStopped = source["pollStopped"];
	    }
	}
	export class LoginURLResult {
	    url: string;
	    state: string;
	
	    static createFrom(source: any = {}) {
	        return new LoginURLResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.state = source["state"];
	    }
	}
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
	export class StoredAccountInfo {
	    userId: string;
	    username: string;
	    email: string;
	    authProvider: string;
	    bffPublicBaseUrl: string;
	    isActive: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StoredAccountInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.userId = source["userId"];
	        this.username = source["username"];
	        this.email = source["email"];
	        this.authProvider = source["authProvider"];
	        this.bffPublicBaseUrl = source["bffPublicBaseUrl"];
	        this.isActive = source["isActive"];
	    }
	}

}

export namespace monitor {
	
	export class AccountStats {
	    accountId: string;
	    username: string;
	    requestCount: number;
	    successCount: number;
	    failureCount: number;
	    totalPromptTokens: number;
	    totalCompletionTokens: number;
	    totalTokens: number;
	    avgResponseTimeMs: number;
	    lastRequestAt: number;
	    weight: number;
	    modelStats: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new AccountStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accountId = source["accountId"];
	        this.username = source["username"];
	        this.requestCount = source["requestCount"];
	        this.successCount = source["successCount"];
	        this.failureCount = source["failureCount"];
	        this.totalPromptTokens = source["totalPromptTokens"];
	        this.totalCompletionTokens = source["totalCompletionTokens"];
	        this.totalTokens = source["totalTokens"];
	        this.avgResponseTimeMs = source["avgResponseTimeMs"];
	        this.lastRequestAt = source["lastRequestAt"];
	        this.weight = source["weight"];
	        this.modelStats = source["modelStats"];
	    }
	}
	export class Snapshot {
	    accounts: AccountStats[];
	    totalReqs: number;
	    totalTokens: number;
	    periodSec: number;
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accounts = this.convertValues(source["accounts"], AccountStats);
	        this.totalReqs = source["totalReqs"];
	        this.totalTokens = source["totalTokens"];
	        this.periodSec = source["periodSec"];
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

export namespace register {
	
	export class Result {
	    email: string;
	    password: string;
	    userId: string;
	    username: string;
	    success: boolean;
	    error?: string;
	    accessToken?: string;
	    bffPublicBaseUrl?: string;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.email = source["email"];
	        this.password = source["password"];
	        this.userId = source["userId"];
	        this.username = source["username"];
	        this.success = source["success"];
	        this.error = source["error"];
	        this.accessToken = source["accessToken"];
	        this.bffPublicBaseUrl = source["bffPublicBaseUrl"];
	    }
	}

}

export namespace settings {
	
	export class StoredSession {
	    accessToken: string;
	    userId: string;
	    username: string;
	    email: string;
	    authProvider: string;
	    bffPublicBaseUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new StoredSession(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accessToken = source["accessToken"];
	        this.userId = source["userId"];
	        this.username = source["username"];
	        this.email = source["email"];
	        this.authProvider = source["authProvider"];
	        this.bffPublicBaseUrl = source["bffPublicBaseUrl"];
	    }
	}
	export class Settings {
	    customAgnesPath: string;
	    proxyEnabled: boolean;
	    proxyPort: number;
	    theme: string;
	    language: string;
	    sessions?: StoredSession[];
	    activeUserId?: string;
	    autoSwitchEnabled: boolean;
	    autoSwitchThreshold: number;
	    emailProvider: string;
	    emailProviderConfig?: Record<string, string>;
	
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
	        this.sessions = this.convertValues(source["sessions"], StoredSession);
	        this.activeUserId = source["activeUserId"];
	        this.autoSwitchEnabled = source["autoSwitchEnabled"];
	        this.autoSwitchThreshold = source["autoSwitchThreshold"];
	        this.emailProvider = source["emailProvider"];
	        this.emailProviderConfig = source["emailProviderConfig"];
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

