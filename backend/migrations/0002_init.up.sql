-- MVP MVP MVP: Boards, Messages, File Areas, Files
-- If more tables needed later, add here.

-- Boards
CREATE TABLE boards (
  id UUID PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT,
  board_type TEXT,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Messages
CREATE TABLE messages (
  id UUID PRIMARY KEY,
  board_id UUID REFERENCES boards(id),
  author_id UUID,
  subject TEXT,
  body TEXT,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- File Areas
CREATE TABLE file_areas (
  id UUID PRIMARY KEY,
  board_id UUID REFERENCES boards(id),
  name TEXT,
  description TEXT,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Files
CREATE TABLE files (
  id UUID PRIMARY KEY,
  area_id UUID REFERENCES file_areas(id),
  uploader_id UUID,
  filename TEXT,
  hash TEXT,
  size_bytes BIGINT,
  uploaded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
