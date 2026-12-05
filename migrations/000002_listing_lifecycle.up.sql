ALTER TABLE listing
    ADD COLUMN status TEXT NOT NULL DEFAULT 'active',
    ADD COLUMN version BIGINT NOT NULL DEFAULT 1,
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN deleted_at TIMESTAMPTZ,
    ADD COLUMN owner_id UUID,
    ADD COLUMN category_id UUID,
    ADD CONSTRAINT listing_status_check CHECK (status IN ('active', 'sold', 'archived')),
    ADD CONSTRAINT listing_price_check CHECK (price > 0);

CREATE INDEX listing_active_created_idx ON listing (created_at DESC, id) WHERE deleted_at IS NULL;
CREATE INDEX listing_owner_idx ON listing (owner_id) WHERE deleted_at IS NULL;
