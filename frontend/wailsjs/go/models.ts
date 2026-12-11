export namespace main {
	
	export class GameInspection {
	    path: string;
	    isWindowsPE: boolean;
	    arch: string;
	    importedDlls: string[];
	    targetDlls: string[];
	    antiCheatAlert: string;
	    gameDir: string;
	    hasManifest: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GameInspection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.isWindowsPE = source["isWindowsPE"];
	        this.arch = source["arch"];
	        this.importedDlls = source["importedDlls"];
	        this.targetDlls = source["targetDlls"];
	        this.antiCheatAlert = source["antiCheatAlert"];
	        this.gameDir = source["gameDir"];
	        this.hasManifest = source["hasManifest"];
	    }
	}
	export class GamepadInfo {
	    path: string;
	    name: string;
	    vendorId: number;
	    productId: number;
	    version: number;
	    busType: number;
	    sdlGuid: string;
	    isXInput: boolean;
	    axes: number;
	    buttons: number;
	
	    static createFrom(source: any = {}) {
	        return new GamepadInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.vendorId = source["vendorId"];
	        this.productId = source["productId"];
	        this.version = source["version"];
	        this.busType = source["busType"];
	        this.sdlGuid = source["sdlGuid"];
	        this.isXInput = source["isXInput"];
	        this.axes = source["axes"];
	        this.buttons = source["buttons"];
	    }
	}
	export class InjectResult {
	    success: boolean;
	    message: string;
	    filesCreated: string[];
	    sdlConfig: string;
	
	    static createFrom(source: any = {}) {
	        return new InjectResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.filesCreated = source["filesCreated"];
	        this.sdlConfig = source["sdlConfig"];
	    }
	}
	export class Profile {
	    name: string;
	    mapping: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new Profile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.mapping = source["mapping"];
	    }
	}

}

