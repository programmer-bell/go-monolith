DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS conversations;
DROP TABLE IF EXISTS favorites;
DROP INDEX IF EXISTS listing_price_idx;
DROP INDEX IF EXISTS listing_city_idx;
DROP INDEX IF EXISTS listing_category_idx;
ALTER TABLE listing DROP CONSTRAINT IF EXISTS listing_category_fk;
