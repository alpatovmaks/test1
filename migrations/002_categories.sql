CREATE TABLE IF NOT EXISTS categories (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT    NOT NULL UNIQUE
);

-- Базовые категории
INSERT OR IGNORE INTO categories (id, name) VALUES
    (1, 'Еда'),
    (2, 'Транспорт'),
    (3, 'Жильё'),
    (4, 'Развлечения'),
    (5, 'Здоровье'),
    (6, 'Прочее');

-- Поле category_id в expenses (SQLite поддерживает ADD COLUMN)
ALTER TABLE expenses ADD COLUMN category_id INTEGER REFERENCES categories(id);

-- Индексы для фильтрации
CREATE INDEX IF NOT EXISTS idx_expenses_category ON expenses(category_id);
CREATE INDEX IF NOT EXISTS idx_expenses_date     ON expenses(date);