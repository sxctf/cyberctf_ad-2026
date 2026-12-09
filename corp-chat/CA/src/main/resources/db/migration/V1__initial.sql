CREATE TABLE user_identities (
                                 uid VARCHAR(255) NOT NULL,
                                 password_hash VARCHAR(255) NOT NULL,
                                 CONSTRAINT pk_user_identities PRIMARY KEY (uid)
);
