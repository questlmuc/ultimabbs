-- MVP: Indexes for performance improvements
CREATE INDEX IF NOT EXISTS idx_messages_board_id ON messages (board_id);
CREATE INDEX IF NOT EXISTS idx_file_areas_board_id ON file_areas (board_id);
