export class AppError extends Error {
    constructor(statusCode,message){
        super(statusCode,message)
        this.statusCode = statusCode
        this.message = message
        this.name = this.constructor.name
    }
}
export class NotFoundError extends AppError {
    constructor(message){
        super(404,message)
    }
}
export class PropertyError extends Error {
    constructor(property){
        super("Нет свойств:", property)
        this.property = property
    }
}
export class ValidationError extends AppError {
    constructor(message){
        super(400,message)
    }
}