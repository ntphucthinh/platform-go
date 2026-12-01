CREATE TABLE IF NOT EXISTS finance_transactions (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    member_id BIGINT NOT NULL,
    type ENUM ('expense', 'income') NOT NULL,
    amount BIGINT UNSIGNED NOT NULL,
    category ENUM ('food', 'shopping', 'utilities', 'healthcare', 'entertainment', 'transport', 'other_expense', 'salary', 'bonus', 'investment', 'other_income') NOT NULL,
    transaction_date DATE NOT NULL, -- YYYY-MM-DD
    note VARCHAR(500) NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL DEFAULT NULL,

    KEY idx_finance_transactions_member_id (member_id),
    KEY idx_finance_transactions_transaction_date (transaction_date)

) ENGINE=InnoDB
  DEFAULT CHARSET=utf8mb4
  COLLATE=utf8mb4_unicode_ci;
