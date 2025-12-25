-- Create accessibility schema
CREATE SCHEMA IF NOT EXISTS accessibility;

-- Track speech interactions for learning and improvement
CREATE TABLE accessibility.speech_interactions (
    id SERIAL PRIMARY KEY,
    organization_id INT NOT NULL REFERENCES organizations.organizations(id),
    account_id INT NOT NULL REFERENCES organizations.accounts(id),
    audio_duration_ms INT,
    transcript TEXT,
    confidence FLOAT,
    identified_intent VARCHAR(255),
    user_confirmed BOOLEAN DEFAULT FALSE,
    clarifying_questions JSONB,
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now(),
    FOREIGN KEY (organization_id) REFERENCES organizations.organizations(id),
    FOREIGN KEY (account_id) REFERENCES organizations.accounts(id)
);

-- Create index for queries by organization and account
CREATE INDEX idx_speech_interactions_org_account 
    ON accessibility.speech_interactions(organization_id, account_id);

CREATE INDEX idx_speech_interactions_created_at 
    ON accessibility.speech_interactions(created_at);

-- Store user's custom vocabulary for better speech recognition
CREATE TABLE accessibility.custom_vocabulary (
    id SERIAL PRIMARY KEY,
    organization_id INT NOT NULL,
    account_id INT NOT NULL,
    word VARCHAR(255) NOT NULL,
    phonetic_spelling VARCHAR(255),
    category VARCHAR(50), -- "medical", "personal", "work", "organization", etc.
    metadata JSONB,
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now(),
    FOREIGN KEY (organization_id) REFERENCES organizations.organizations(id),
    FOREIGN KEY (account_id) REFERENCES organizations.accounts(id),
    UNIQUE(organization_id, account_id, word)
);

CREATE INDEX idx_custom_vocabulary_category 
    ON accessibility.custom_vocabulary(organization_id, category);

-- User accessibility preferences
CREATE TABLE accessibility.user_preferences (
    id SERIAL PRIMARY KEY,
    organization_id INT NOT NULL,
    account_id INT NOT NULL,
    speech_enabled BOOLEAN DEFAULT TRUE,
    preferred_language VARCHAR(10) DEFAULT 'en-US',
    speech_speed FLOAT DEFAULT 1.0,
    font_size_multiplier FLOAT DEFAULT 1.0,
    high_contrast_mode BOOLEAN DEFAULT FALSE,
    screen_reader_mode BOOLEAN DEFAULT FALSE,
    captions_enabled BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now(),
    FOREIGN KEY (organization_id) REFERENCES organizations.organizations(id),
    FOREIGN KEY (account_id) REFERENCES organizations.accounts(id),
    UNIQUE(organization_id, account_id)
);

COMMENT ON TABLE accessibility.speech_interactions IS 'Tracks all speech-to-text interactions for learning and improvement';
COMMENT ON TABLE accessibility.custom_vocabulary IS 'User-defined vocabulary to improve speech recognition accuracy';
COMMENT ON TABLE accessibility.user_preferences IS 'User accessibility settings and preferences';
