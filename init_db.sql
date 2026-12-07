CREATE TABLE tasks (
    ID SERIAL PRIMARY KEY,
    Title VARCHAR(200) NOT NULL,
    Description TEXT NOT NULL,
    Status VARCHAR(20) NOT NULL DEFAULT 'todo', --todo, in_progress, done, canceled
    Created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    Updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO tasks (Title, Description, Status)
VALUES
    ('Настроить базу данных', 'Установить PostgreSQL и создать схему tasks', 'done'),
    ('Разработать API', 'Реализовать REST API для управления задачами', 'in_progress'),
    ('Написать документацию', 'Подготовить README и описание эндпоинтов', 'todo');