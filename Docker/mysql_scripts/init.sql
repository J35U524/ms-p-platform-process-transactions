DROP TABLE IF EXISTS transactions;

CREATE TABLE transactions (
  id                 INT NOT NULL,
  account            VARCHAR(20) NOT NULL,
  transaction_date   DATE NOT NULL,
  transaction_time   TIME NOT NULL,
  transaction_type   ENUM('debit', 'credit') NOT NULL,          
  reference          VARCHAR(50),
  amount             DECIMAL(15, 2) NOT NULL,
  batchId            VARCHAR(50) NOT NULL
);

