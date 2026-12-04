import path from "node:path"
import { AppError } from "./appError.mjs"
import fs from "node:fs/promises"
const __dirname = import.meta.dirname
export const errorHandler = async(err,req,res,next)=>{
    if(err instanceof AppError){
        console.log(err)
        const date = new Date()
        await fs.appendFile(path.join(__dirname + "/error.txt"),String(date.toISOString() + " " + err.stack + "\n\n"))
        res.status(err.statusCode).json({err: err.message})
    }
    else{
        console.log(err)
        res.status(500).json("Internal server error")
    }
}