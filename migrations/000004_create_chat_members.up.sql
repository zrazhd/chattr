CREATE TABLE chat_members(
	chat_id VARCHAR(100) REFERENCES chats(id) ON DELETE CASCADE,
	user_id VARCHAR(100) REFERENCES users(id) ON DELETE CASCADE,
	role VARCHAR(100) CHECK (role IN('owner', 'member'))
	joined_at TIMESTAMPTZ
)
