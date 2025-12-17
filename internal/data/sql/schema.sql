CREATE TABLE families (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    notes TEXT
);

CREATE TABLE children (
    id BIGSERIAL PRIMARY KEY,
    family_id BIGINT NOT NULL REFERENCES families(id),
    name TEXT NOT NULL,
    age INT NOT NULL,
    pant_size TEXT NOT NULL,
    shirt_size TEXT NOT NULL,
    shoe_size TEXT,
    favorite_color TEXT,
    notes TEXT
);

CREATE TABLE child_wishes (
    id BIGSERIAL PRIMARY KEY,
    child_id BIGINT NOT NULL REFERENCES children(id),
    item TEXT NOT NULL,
    details TEXT
);

CREATE TABLE family_wishes (
    id BIGSERIAL PRIMARY KEY,
    family_id BIGINT NOT NULL REFERENCES families(id),
    item TEXT NOT NULL,
    details TEXT
);

CREATE TABLE members (
    id BIGSERIAL PRIMARY KEY,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    email TEXT NOT NULL
);

CREATE TABLE assignments (
    family_id BIGINT NOT NULL REFERENCES families(id),
    member_id BIGINT NOT NULL REFERENCES members(id),
    PRIMARY KEY (family_id, member_id)
);
