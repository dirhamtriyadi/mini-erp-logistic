-- Unknown historical reference weights stay NULL; never invent a zero or
-- copy today's master data into a historical load.
ALTER TABLE items ADD COLUMN unit_weight_kg NUMERIC(14,3) CHECK(unit_weight_kg > 0 AND unit_weight_kg < 100000000000);
ALTER TABLE loads ADD COLUMN unit_weight_kg NUMERIC(14,3) CHECK(unit_weight_kg > 0 AND unit_weight_kg < 100000000000);
