-- Original course prices, captured 2026-08-19 13:50 before repricing everything to 1.00 for
-- live testing of the CutLuy checkout. Run this to put them back.
BEGIN;
UPDATE tbl_courses SET price = 29.99 WHERE id = 1;
UPDATE tbl_courses SET price = 19.99 WHERE id = 2;
UPDATE tbl_courses SET price = 24.99 WHERE id = 3;
UPDATE tbl_courses SET price = 29.99 WHERE id = 4;
UPDATE tbl_courses SET price = 24.00 WHERE id = 5;
UPDATE tbl_courses SET price = 19.50 WHERE id = 6;
COMMIT;
