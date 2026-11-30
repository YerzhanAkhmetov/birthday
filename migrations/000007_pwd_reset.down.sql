ALTER TABLE app_user DROP COLUMN IF EXISTS pwd_reset_attempts CASCADE;
ALTER TABLE app_user DROP COLUMN IF EXISTS pwd_reset_expires_at CASCADE;
ALTER TABLE app_user DROP COLUMN IF EXISTS pwd_reset_code_hash CASCADE;
