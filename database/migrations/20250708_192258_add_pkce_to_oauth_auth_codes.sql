-- add_pkce_to_oauth_auth_codes migration
-- Created: 20250708_192258

-- Up migration
-- Add PKCE columns to oauth_auth_codes table
ALTER TABLE oauth_auth_codes ADD COLUMN code_challenge VARCHAR(128);
ALTER TABLE oauth_auth_codes ADD COLUMN code_challenge_method VARCHAR(10);

-- Create index for code_challenge for faster lookups
CREATE INDEX IF NOT EXISTS idx_oauth_auth_codes_code_challenge ON oauth_auth_codes(code_challenge);

-- Add comments
COMMENT ON COLUMN oauth_auth_codes.code_challenge IS 'PKCE code challenge for OAuth2 authorization';
COMMENT ON COLUMN oauth_auth_codes.code_challenge_method IS 'PKCE code challenge method (plain or S256)';

-- Down migration
-- Remove PKCE columns from oauth_auth_codes table
-- DROP INDEX IF EXISTS idx_oauth_auth_codes_code_challenge;
-- ALTER TABLE oauth_auth_codes DROP COLUMN code_challenge_method;
-- ALTER TABLE oauth_auth_codes DROP COLUMN code_challenge;
