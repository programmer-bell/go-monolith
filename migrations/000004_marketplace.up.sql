ALTER TABLE listing
    ADD CONSTRAINT listing_category_fk FOREIGN KEY (category_id) REFERENCES categories(id);

INSERT INTO categories (slug, name) VALUES
    ('electronics', 'Electronics'),
    ('vehicles', 'Vehicles'),
    ('property', 'Property'),
    ('furniture', 'Furniture'),
    ('jobs', 'Jobs')
ON CONFLICT (slug) DO NOTHING;

CREATE TABLE favorites (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    listing_id UUID NOT NULL REFERENCES listing(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, listing_id)
);

CREATE TABLE conversations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id UUID NOT NULL REFERENCES listing(id) ON DELETE CASCADE,
    buyer_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (listing_id, buyer_id)
);

CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    sender_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    body TEXT NOT NULL CHECK (btrim(body) <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX listing_category_idx ON listing(category_id) WHERE deleted_at IS NULL;
CREATE INDEX listing_city_idx ON listing(city) WHERE deleted_at IS NULL;
CREATE INDEX listing_price_idx ON listing(price) WHERE deleted_at IS NULL;
CREATE INDEX messages_conversation_created_idx ON messages(conversation_id, created_at);
