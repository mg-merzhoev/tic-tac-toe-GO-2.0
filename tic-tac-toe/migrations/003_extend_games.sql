-- Игроки, состояние хода и время создания игры.
ALTER TABLE games
    ADD COLUMN IF NOT EXISTS player_id   UUID,
    ADD COLUMN IF NOT EXISTS player_x_id UUID,
    ADD COLUMN IF NOT EXISTS player_o_id UUID,
    ADD COLUMN IF NOT EXISTS created_at  TIMESTAMPTZ NOT NULL DEFAULT now();

CREATE INDEX IF NOT EXISTS games_waiting_idx
    ON games (created_at DESC)
    WHERE status = 'waiting_for_players';