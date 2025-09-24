-- seed_data.sql
INSERT INTO roles (name) VALUES ('admin') ON CONFLICT DO NOTHING;
INSERT INTO roles (name) VALUES ('employer') ON CONFLICT DO NOTHING;
INSERT INTO roles (name) VALUES ('candidate') ON CONFLICT DO NOTHING;