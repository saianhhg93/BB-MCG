BEGIN;

DELETE FROM data.data_tbl_quest_require r
WHERE (
    r.id BETWEEN 8401 AND 8513
    OR r.id IN (8522, 8548, 8780)
    OR r.id BETWEEN 8949 AND 8952
)
AND (
    r.qid IS NULL
    OR NOT EXISTS (SELECT 1 FROM data.data_tbl_quest q WHERE q.id = r.qid)
);

DELETE FROM data.data_tbl_quest_award a
WHERE a.id IN (2631, 2751)
AND (
    a.qid IS NULL
    OR NOT EXISTS (SELECT 1 FROM data.data_tbl_quest q WHERE q.id = a.qid)
);

DELETE FROM data.data_tbl_quest_pre p
WHERE p.id = 3675
AND (
    p.qid IS NULL
    OR NOT EXISTS (SELECT 1 FROM data.data_tbl_quest q WHERE q.id = p.qid)
);

COMMIT;
