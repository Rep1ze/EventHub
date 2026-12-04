import pg from "pg";
import { ValidationError } from "../../error/appError.mjs";

export const bookingsPost = async(req,res)=>{
    try{

        const events = {event_id, user_name, seats} = req.body
        if(!event_id || !user_name || !seats || seats > 0 ){
            throw new ValidationError("Неверные данные")
        }

        const updateRes = await pg.Pool.query(
            `UPDATE events 
            SET available_seats = available_seats - $1 
            WHERE id = $2 AND available_seats >= $1`,
            [seats, event_id]
        )

        if (updateRes.rowCount === 0) {
            throw new ValidationError('Недостаточно мест или мероприятие не найдено')
        }

        await pg.Pool.query(
            'INSERT INTO bookings (event_id, seats, user_name) VALUES ($1, $2)',
            [event_id, seats]
        )
        res.status(201).json({message: "бронь создана"})
        }
        catch(e){
            console.log(e)
            res.status(500).json({err : 'Internal error'})
        }
}
export const bookingGet = (req,res)=>{
 try { 
        const result = await pool.query(`
            SELECT 
                b.id, 
                b.user_name, 
                b.seats, 
                b.created_at, 
                e.title AS event_title 
            FROM bookings b
            JOIN events e ON b.event_id = e.id
            ORDER BY b.created_at DESC
        `);

        
        res.status(200).json(result.rows)

    } catch (error) {
        console.error(error)
        res.status(500).json({ error: 'Ошибка при получении броней' })
    }
}