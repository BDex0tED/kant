CREATE TABLE users (
                       id UUID PRIMARY KEY DEFAULT uuidv7(),
                       email TEXT NOT NULL UNIQUE,
                       password_hash TEXT NOT NULL,
                       target_low DOUBLE PRECISION NOT NULL DEFAULT 3.9,
                       target_high DOUBLE PRECISION NOT NULL DEFAULT 10.0,
                       created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE glucose_readings (
                                  id UUID PRIMARY KEY DEFAULT uuidv7(),
                                  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                                  value DOUBLE PRECISION NOT NULL,
                                  unit TEXT NOT NULL CHECK (unit IN ('mmol/L', 'mg/dL')),
                                  context TEXT NOT NULL,
                                  notes TEXT,
                                  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE insulin_doses (
                               id UUID PRIMARY KEY DEFAULT uuidv7(),
                               user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                               units DOUBLE PRECISION NOT NULL,
                               type TEXT NOT NULL,
                               notes TEXT,
                               created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE carb_intakes (
                              id UUID PRIMARY KEY DEFAULT uuidv7(),
                              user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                              carbs_grams INTEGER NOT NULL,
                              description TEXT NOT NULL,
                              created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_glucose_readings_user_id ON glucose_readings(user_id);
CREATE INDEX idx_glucose_readings_created_at ON glucose_readings(created_at);
CREATE INDEX idx_insulin_doses_user_id ON insulin_doses(user_id);
CREATE INDEX idx_insulin_doses_created_at ON insulin_doses(created_at);
CREATE INDEX idx_carb_intakes_user_id ON carb_intakes(user_id);
CREATE INDEX idx_carb_intakes_created_at ON carb_intakes(created_at);