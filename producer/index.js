const express = require("express");
const mysql = require("mysql2");
const { v4: uuidv4 } = require("uuid");

const app = express();
app.use(express.json());

const db = mysql.createConnection({
  host: "mysql",
  user: "root",
  password: "root",
  database: "outboxdb",
});

app.post("/write", (req, res) => {
  const id = uuidv4();
  const message = `Mensagem aleatória: ${Math.random()}`;
  const query = "INSERT INTO outbox (id, message) VALUES (?, ?)";
  db.execute(query, [id, message], (err) => {
    if (err) return res.status(500).send(err.message);
    res.send({ id, message });
  });
});

app.listen(3000, () => console.log("Producer rodando na porta 3000"));
