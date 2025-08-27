CREATE TABLE IF NOT EXISTS outbox (
  id VARCHAR(36) PRIMARY KEY,
  message TEXT NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Garantir que o MySQL esteja configurado para CDC
SET GLOBAL binlog_format = 'ROW';
SET GLOBAL binlog_row_image = 'FULL';