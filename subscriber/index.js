const { Kafka } = require("kafkajs");

const kafka = new Kafka({
  clientId: "subscriber",
  brokers: ["kafka:9092"],
});

const consumer = kafka.consumer({ groupId: "outbox-group" });

const run = async () => {
  await consumer.connect();
  await consumer.subscribe({
    topic: "outboxdb.outboxdb.outboxes",
    fromBeginning: true,
  });

  await consumer.run({
    eachMessage: async ({ topic, partition, message }) => {
      console.log(`Mensagem recebida: ${message.value.toString()}`);
    },
  });
};

run().catch(console.error);
