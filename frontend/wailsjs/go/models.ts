export namespace main {
	
	export class DirListing {
	    path: string;
	    parent: string;
	    dirs: string[];
	    files: string[];
	
	    static createFrom(source: any = {}) {
	        return new DirListing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.parent = source["parent"];
	        this.dirs = source["dirs"];
	        this.files = source["files"];
	    }
	}

}

