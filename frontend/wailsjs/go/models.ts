export namespace database {
	
	export class FlashCard {
	    id: number;
	    topic: string;
	    question: string;
	    answer: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new FlashCard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.topic = source["topic"];
	        this.question = source["question"];
	        this.answer = source["answer"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class Task {
	    id: number;
	    title: string;
	    description: string;
	    priority: string;
	    category: string;
	    dueDate: string;
	    isCompleted: boolean;
	    isImportant: boolean;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.priority = source["priority"];
	        this.category = source["category"];
	        this.dueDate = source["dueDate"];
	        this.isCompleted = source["isCompleted"];
	        this.isImportant = source["isImportant"];
	        this.createdAt = source["createdAt"];
	    }
	}

}

