CREATE VIEW active_pay AS
SELECT
  employees.id AS employee_id,
  employees.department_id,
  employees.job_level_id,
  employees.country_code,
  employees.gender,
  current_salaries.annual_amount_usd
FROM employees
JOIN current_salaries ON current_salaries.employee_id = employees.id
WHERE employees.terminated_on IS NULL OR employees.terminated_on > current_date;
