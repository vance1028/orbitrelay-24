DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'telemetry_readings' AND column_name = 'value'
    ) THEN
        ALTER TABLE telemetry_readings RENAME COLUMN value TO risk_score;
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'telemetry_readings' AND column_name = 'unit'
    ) THEN
        ALTER TABLE telemetry_readings RENAME COLUMN unit TO scale;
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'telemetry_readings' AND column_name = 'limit_value'
    ) THEN
        ALTER TABLE telemetry_readings RENAME COLUMN limit_value TO alert_threshold;
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'telemetry_readings' AND column_name = 'measured_at'
    ) THEN
        ALTER TABLE telemetry_readings RENAME COLUMN measured_at TO observed_at;
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'telemetry_readings_risk_score_nonnegative') THEN
        ALTER TABLE telemetry_readings
            ADD CONSTRAINT telemetry_readings_risk_score_nonnegative CHECK (risk_score >= 0);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'telemetry_readings_alert_threshold_nonnegative') THEN
        ALTER TABLE telemetry_readings
            ADD CONSTRAINT telemetry_readings_alert_threshold_nonnegative CHECK (alert_threshold >= 0);
    END IF;
END $$;

ALTER TABLE telemetry_alerts DROP CONSTRAINT IF EXISTS telemetry_alerts_kind_check;
UPDATE telemetry_alerts SET kind = 'reassess' WHERE kind = 'retask';
ALTER TABLE telemetry_alerts
    ADD CONSTRAINT telemetry_alerts_kind_check CHECK (kind IN ('reassess', 'repeat_satellite', 'safety_adjustment', 'close_record'));
