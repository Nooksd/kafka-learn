-- Criar usuário e conceder permissões para conexões remotas
CREATE USER IF NOT EXISTS 'user'@'%' IDENTIFIED BY 'password';
GRANT ALL PRIVILEGES ON outboxdb.* TO 'user'@'%';

-- Permitir que o root conecte de qualquer IP (útil para debug)
CREATE USER IF NOT EXISTS 'root'@'%' IDENTIFIED BY 'root';
GRANT ALL PRIVILEGES ON *.* TO 'root'@'%' WITH GRANT OPTION;

-- Aplicar as mudanças
FLUSH PRIVILEGES;