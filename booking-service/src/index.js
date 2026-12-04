// TODO: express, cors, json, порт 3000
import express from "express"
import cors from "cors"
import PG from "pg"
import { port } from "../env/env.mjs"
import { NotFoundError } from "../error/appError.mjs"
import { errorHandler } from "../error/errorHandler.mjs"
import router from "./routes/bookings"


const app = express()

app.use(express.json())
app.use(express.urlencoded({extended:true}))
app.use("/api",router)
app.all('/{*splat}',(req,res)=>{
    throw new NotFoundError("Страница не найдена")
})

app.use(errorHandler)
app.listen(port,()=>{
    console.log(`server start on http://localhost:${port}`)
})



