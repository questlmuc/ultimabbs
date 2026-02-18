-- Add author TEXT column to messages (MVP uses plain text, not FK)
ALTER TABLE messages ADD COLUMN IF NOT EXISTS author TEXT DEFAULT '';
