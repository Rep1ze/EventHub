// TODO: POST /api/bookings, GET /api/bookings
import express from "express"
import {bookingGet, bookingsPost } from "../controllers/bookings"
const router = express()

router.post("bookings",bookingsPost)

router.get("/bookings",bookingGet)

export default router