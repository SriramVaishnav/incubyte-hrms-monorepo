INSERT INTO currencies (code, name, minor_unit_digits, usd_rate, rate_as_of) VALUES
  ('USD', 'US Dollar', 2, 1, '2026-12-01'),
  ('GBP', 'British Pound', 2, 1.27, '2026-12-01'),
  ('EUR', 'Euro', 2, 1.08, '2026-12-01'),
  ('INR', 'Indian Rupee', 2, 0.012, '2026-12-01'),
  ('CAD', 'Canadian Dollar', 2, 0.73, '2026-12-01'),
  ('AUD', 'Australian Dollar', 2, 0.66, '2026-12-01'),
  ('SGD', 'Singapore Dollar', 2, 0.74, '2026-12-01'),
  ('JPY', 'Japanese Yen', 0, 0.0067, '2026-12-01'),
  ('BRL', 'Brazilian Real', 2, 0.18, '2026-12-01');

INSERT INTO countries (code, name, currency_code) VALUES
  ('US', 'United States', 'USD'),
  ('GB', 'United Kingdom', 'GBP'),
  ('DE', 'Germany', 'EUR'),
  ('FR', 'France', 'EUR'),
  ('IN', 'India', 'INR'),
  ('CA', 'Canada', 'CAD'),
  ('AU', 'Australia', 'AUD'),
  ('SG', 'Singapore', 'SGD'),
  ('JP', 'Japan', 'JPY'),
  ('BR', 'Brazil', 'BRL');

INSERT INTO departments (id, name) VALUES
  (1, 'Engineering'),
  (2, 'Product'),
  (3, 'Design'),
  (4, 'Sales'),
  (5, 'Marketing'),
  (6, 'Customer Support'),
  (7, 'Finance'),
  (8, 'People'),
  (9, 'Operations'),
  (10, 'Legal');

INSERT INTO job_levels (id, code, name) VALUES
  (1, 'L1', 'Associate'),
  (2, 'L2', 'Intermediate'),
  (3, 'L3', 'Senior'),
  (4, 'L4', 'Lead'),
  (5, 'L5', 'Manager'),
  (6, 'L6', 'Director'),
  (7, 'L7', 'Vice President');
