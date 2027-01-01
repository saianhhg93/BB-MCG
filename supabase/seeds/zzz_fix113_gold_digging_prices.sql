-- FIX_113: prices for 15 goods of Dao Kim that no gold shop sells but a credit shop does.
-- Credit shop 3 sells three boxes for 600 points that cost 1488 gold in the gold shop, so 1 point is worth 2.48 gold. Each price is the
-- highest point price of the item in shop 3 x 2.48 x 75%, the share already approved for goods from the gold shop.
-- Only prices that were never set (0) are filled in. Goods without any price stay off the shelf.
BEGIN;

UPDATE data.data_tbl_gold_digging AS g
SET price = v.price
FROM (VALUES
    (3012, 1116),
    (5906, 1860),
    (5907, 2232),
    (5358, 3720),
    (3836, 5580),
    (5355, 5580),
    (5214, 6510),
    (4787, 7440),
    (5890, 7440),
    (3621, 9300),
    (5213, 10230),
    (5904, 11160),
    (3755, 27900),
    (4602, 37200),
    (4965, 55800)
) AS v (item_id, price)
WHERE g.item_id = v.item_id AND g.price = 0;

COMMIT;
