-- Таблица текущих игр (заменяет sync.Map из datasource/storage.go).
CREATE TABLE IF NOT EXISTS games (
    id     UUID  PRIMARY KEY,
    status TEXT  NOT NULL,
    -- поле 3x3 хранится как JSON: {"cells": [[0,0,0],[0,0,0],[0,0,0]]}
    field  JSONB NOT NULL
);