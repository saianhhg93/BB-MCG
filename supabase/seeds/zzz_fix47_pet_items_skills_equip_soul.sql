-- FIX_47: marks of the pet skills enhanced by the gear in Thuộc Tính I / II: ◆name◆ for purple gear, ★name★ for orange.
-- The rows and their links (ex_sid1, ex_sid3) already exist; only the marks in the skill and buff names change, with the
-- spaces inside them. Player titles use the old mark as a frame ("colour|ㄨ|ㄨ") and are not touched.
-- The client files get the same names from bin/patch_item_text.exe. Safe to run repeatedly.

begin;

update data.data_tbl_skill
set name = regexp_replace(regexp_replace(translate(name, '∮ㄨ', '◆★'), '([◆★])[ 　]+', '\1', 'g'), '[ 　]+([◆★])', '\1', 'g')
where name ~ '[∮ㄨ]';

update data.data_tbl_buff
set name = regexp_replace(regexp_replace(translate(name, '∮ㄨ', '◆★'), '([◆★])[ 　]+', '\1', 'g'), '[ 　]+([◆★])', '\1', 'g')
where name ~ '[∮ㄨ]';

commit;
