export namespace account {
	
	export class ProxyConfig {
	    enabled: boolean;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.url = source["url"];
	    }
	}
	export class LoginRequest {
	    type: string;
	    endpoint: string;
	    username: string;
	    password: string;
	    displayName: string;
	    rememberPassword: boolean;
	    autoLogin: boolean;
	    proxy: ProxyConfig;
	
	    static createFrom(source: any = {}) {
	        return new LoginRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.endpoint = source["endpoint"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.displayName = source["displayName"];
	        this.rememberPassword = source["rememberPassword"];
	        this.autoLogin = source["autoLogin"];
	        this.proxy = this.convertValues(source["proxy"], ProxyConfig);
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
	export class PublicAccount {
	    id: string;
	    type: string;
	    endpoint: string;
	    displayName: string;
	    username: string;
	    userId?: string;
	    serverName?: string;
	    rememberPassword: boolean;
	    autoLogin: boolean;
	    proxy: ProxyConfig;
	    lastLoginAt?: string;
	    lastUsedAt?: string;
	    canAutoLogin: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PublicAccount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.endpoint = source["endpoint"];
	        this.displayName = source["displayName"];
	        this.username = source["username"];
	        this.userId = source["userId"];
	        this.serverName = source["serverName"];
	        this.rememberPassword = source["rememberPassword"];
	        this.autoLogin = source["autoLogin"];
	        this.proxy = this.convertValues(source["proxy"], ProxyConfig);
	        this.lastLoginAt = source["lastLoginAt"];
	        this.lastUsedAt = source["lastUsedAt"];
	        this.canAutoLogin = source["canAutoLogin"];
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
	export class LoginResponse {
	    account: PublicAccount;
	    libraries: emby.Library[];
	    libraryError?: string;
	
	    static createFrom(source: any = {}) {
	        return new LoginResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.account = this.convertValues(source["account"], PublicAccount);
	        this.libraries = this.convertValues(source["libraries"], emby.Library);
	        this.libraryError = source["libraryError"];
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
	
	
	export class SelectAccountResponse {
	    account: PublicAccount;
	    libraries: emby.Library[];
	    libraryError?: string;
	    needsLogin: boolean;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new SelectAccountResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.account = this.convertValues(source["account"], PublicAccount);
	        this.libraries = this.convertValues(source["libraries"], emby.Library);
	        this.libraryError = source["libraryError"];
	        this.needsLogin = source["needsLogin"];
	        this.message = source["message"];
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
	export class UpdateProxyRequest {
	    accountId: string;
	    proxy: ProxyConfig;
	
	    static createFrom(source: any = {}) {
	        return new UpdateProxyRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accountId = source["accountId"];
	        this.proxy = this.convertValues(source["proxy"], ProxyConfig);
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

export namespace emby {
	
	export class ItemSummary {
	    id: string;
	    name: string;
	    type: string;
	    overview?: string;
	    productionYear?: number;
	    runTimeTicks?: number;
	    communityRating?: number;
	    seriesId?: string;
	    seriesName?: string;
	    seasonId?: string;
	    seasonName?: string;
	    parentIndexNumber?: number;
	    indexNumber?: number;
	    imageUrl?: string;
	    backdropUrl?: string;
	    mediaType?: string;
	    played: boolean;
	    playbackPositionTicks?: number;
	
	    static createFrom(source: any = {}) {
	        return new ItemSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.overview = source["overview"];
	        this.productionYear = source["productionYear"];
	        this.runTimeTicks = source["runTimeTicks"];
	        this.communityRating = source["communityRating"];
	        this.seriesId = source["seriesId"];
	        this.seriesName = source["seriesName"];
	        this.seasonId = source["seasonId"];
	        this.seasonName = source["seasonName"];
	        this.parentIndexNumber = source["parentIndexNumber"];
	        this.indexNumber = source["indexNumber"];
	        this.imageUrl = source["imageUrl"];
	        this.backdropUrl = source["backdropUrl"];
	        this.mediaType = source["mediaType"];
	        this.played = source["played"];
	        this.playbackPositionTicks = source["playbackPositionTicks"];
	    }
	}
	export class Person {
	    id: string;
	    name: string;
	    role?: string;
	    type?: string;
	    imageUrl?: string;
	
	    static createFrom(source: any = {}) {
	        return new Person(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.role = source["role"];
	        this.type = source["type"];
	        this.imageUrl = source["imageUrl"];
	    }
	}
	export class MediaSource {
	    id: string;
	    name: string;
	    container?: string;
	    size?: number;
	    bitrate?: number;
	    path?: string;
	    directStreamUrl?: string;
	    width?: number;
	    height?: number;
	
	    static createFrom(source: any = {}) {
	        return new MediaSource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.container = source["container"];
	        this.size = source["size"];
	        this.bitrate = source["bitrate"];
	        this.path = source["path"];
	        this.directStreamUrl = source["directStreamUrl"];
	        this.width = source["width"];
	        this.height = source["height"];
	    }
	}
	export class ItemDetail {
	    id: string;
	    name: string;
	    type: string;
	    overview?: string;
	    productionYear?: number;
	    runTimeTicks?: number;
	    communityRating?: number;
	    seriesId?: string;
	    seriesName?: string;
	    seasonId?: string;
	    seasonName?: string;
	    parentIndexNumber?: number;
	    indexNumber?: number;
	    imageUrl?: string;
	    backdropUrl?: string;
	    mediaType?: string;
	    played: boolean;
	    playbackPositionTicks?: number;
	    genres: string[];
	    tags: string[];
	    mediaSources: MediaSource[];
	    people?: Person[];
	    seasons?: ItemSummary[];
	    episodes?: ItemSummary[];
	    similarItems?: ItemSummary[];
	
	    static createFrom(source: any = {}) {
	        return new ItemDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.overview = source["overview"];
	        this.productionYear = source["productionYear"];
	        this.runTimeTicks = source["runTimeTicks"];
	        this.communityRating = source["communityRating"];
	        this.seriesId = source["seriesId"];
	        this.seriesName = source["seriesName"];
	        this.seasonId = source["seasonId"];
	        this.seasonName = source["seasonName"];
	        this.parentIndexNumber = source["parentIndexNumber"];
	        this.indexNumber = source["indexNumber"];
	        this.imageUrl = source["imageUrl"];
	        this.backdropUrl = source["backdropUrl"];
	        this.mediaType = source["mediaType"];
	        this.played = source["played"];
	        this.playbackPositionTicks = source["playbackPositionTicks"];
	        this.genres = source["genres"];
	        this.tags = source["tags"];
	        this.mediaSources = this.convertValues(source["mediaSources"], MediaSource);
	        this.people = this.convertValues(source["people"], Person);
	        this.seasons = this.convertValues(source["seasons"], ItemSummary);
	        this.episodes = this.convertValues(source["episodes"], ItemSummary);
	        this.similarItems = this.convertValues(source["similarItems"], ItemSummary);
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
	
	export class ItemsQuery {
	    parentId: string;
	    startIndex: number;
	    limit: number;
	    sortBy: string;
	    sortOrder: string;
	    filter: string;
	    searchTerm: string;
	
	    static createFrom(source: any = {}) {
	        return new ItemsQuery(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.parentId = source["parentId"];
	        this.startIndex = source["startIndex"];
	        this.limit = source["limit"];
	        this.sortBy = source["sortBy"];
	        this.sortOrder = source["sortOrder"];
	        this.filter = source["filter"];
	        this.searchTerm = source["searchTerm"];
	    }
	}
	export class Library {
	    id: string;
	    name: string;
	    collectionType: string;
	    type: string;
	
	    static createFrom(source: any = {}) {
	        return new Library(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.collectionType = source["collectionType"];
	        this.type = source["type"];
	    }
	}
	
	export class PagedItems {
	    items: ItemSummary[];
	    totalRecordCount: number;
	
	    static createFrom(source: any = {}) {
	        return new PagedItems(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], ItemSummary);
	        this.totalRecordCount = source["totalRecordCount"];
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

export namespace player {
	
	export class StartRequest {
	    accountId: string;
	    itemId: string;
	    itemName: string;
	    mediaSourceId: string;
	
	    static createFrom(source: any = {}) {
	        return new StartRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accountId = source["accountId"];
	        this.itemId = source["itemId"];
	        this.itemName = source["itemName"];
	        this.mediaSourceId = source["mediaSourceId"];
	    }
	}
	export class StartResponse {
	    sessionId: number;
	    localUrl: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new StartResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.localUrl = source["localUrl"];
	        this.message = source["message"];
	    }
	}

}

export namespace settings {
	
	export class MPVStatus {
	    path: string;
	    found: boolean;
	    version: string;
	    error?: string;
	    fromPath: boolean;
	    configured: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MPVStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.found = source["found"];
	        this.version = source["version"];
	        this.error = source["error"];
	        this.fromPath = source["fromPath"];
	        this.configured = source["configured"];
	    }
	}

}

export namespace stats {
	
	export class Aggregate {
	    key: string;
	    totalBytes: number;
	    totalSeconds: number;
	    totalSessions: number;
	
	    static createFrom(source: any = {}) {
	        return new Aggregate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.totalBytes = source["totalBytes"];
	        this.totalSeconds = source["totalSeconds"];
	        this.totalSessions = source["totalSessions"];
	    }
	}
	export class Session {
	    id: number;
	    accountId: string;
	    itemId: string;
	    itemName: string;
	    startedAt: string;
	    endedAt?: string;
	    durationSeconds: number;
	    bytesTransferred: number;
	
	    static createFrom(source: any = {}) {
	        return new Session(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.accountId = source["accountId"];
	        this.itemId = source["itemId"];
	        this.itemName = source["itemName"];
	        this.startedAt = source["startedAt"];
	        this.endedAt = source["endedAt"];
	        this.durationSeconds = source["durationSeconds"];
	        this.bytesTransferred = source["bytesTransferred"];
	    }
	}
	export class Summary {
	    totalBytes: number;
	    totalSeconds: number;
	    totalSessions: number;
	    recentSessions: Session[];
	    byAccount: Aggregate[];
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalBytes = source["totalBytes"];
	        this.totalSeconds = source["totalSeconds"];
	        this.totalSessions = source["totalSessions"];
	        this.recentSessions = this.convertValues(source["recentSessions"], Session);
	        this.byAccount = this.convertValues(source["byAccount"], Aggregate);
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

