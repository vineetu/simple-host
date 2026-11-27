package manage

const q = `SELECT s.id FROM sites s JOIN people p ON p.id = s.owner_id`
