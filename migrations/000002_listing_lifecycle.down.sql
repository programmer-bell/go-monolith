DROP INDEX IF EXISTS listing_owner_idx;
DROP INDEX IF EXISTS listing_active_created_idx;

ALTER TABLE listing
    DROP CONSTRAINT IF EXISTS listing_price_check,
    DROP CONSTRAINT IF EXISTS listing_status_check,
    DROP COLUMN IF EXISTS category_id,
    DROP COLUMN IF EXISTS owner_id,
    DROP COLUMN IF EXISTS deleted_at,
    DROP COLUMN IF EXISTS updated_at,
    DROP COLUMN IF EXISTS version,
    DROP COLUMN IF EXISTS status;
