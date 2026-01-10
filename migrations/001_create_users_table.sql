CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    first_name VARCHAR(20),
    last_name VARCHAR(20),
    biography VARCHAR(450)
);

---- create above / drop below ----

DROP TABLE users
