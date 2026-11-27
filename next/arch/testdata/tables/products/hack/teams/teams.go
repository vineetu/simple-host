package teams

const q = `SELECT id FROM people WHERE email = $1`
const c = `CREATE TABLE hack_extra (id INT)`
