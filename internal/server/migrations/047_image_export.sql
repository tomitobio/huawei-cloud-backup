-- Image export options: rebuild a system backup as a qcow2 image in OBS.
ALTER TABLE runs ADD COLUMN export JSONB;
