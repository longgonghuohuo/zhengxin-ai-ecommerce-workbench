-- 重启后核对媒体模型单价（image_price 元/张, second_price 元/秒）。
-- 正常情况 backfillModelPrices 已自动灌好；若为空可手动跑下面的 UPDATE 兜底。
SELECT name, model_type, image_price, second_price
FROM mm_model
WHERE deleted_at IS NULL AND model_type IN ('image', 'video')
ORDER BY model_type, name;

-- 兜底（仅在 backfill 未生效、且未手动调过价时使用）：
-- UPDATE mm_model SET image_price = v.img, second_price = v.sec
-- FROM (VALUES
--   ('doubao-seedream-4-0-250828', 0.2, 0),
--   ('gpt-image-2', 0.3, 0),
--   ('gemini-3-pro-image-preview', 0.5, 0),
--   ('doubao-seedance-1-0-pro-250528', 0, 1.0),
--   ('veo3', 0, 3.0),
--   ('sora-2', 0, 1.5)
-- ) AS v(name, img, sec)
-- WHERE mm_model.name = v.name AND mm_model.deleted_at IS NULL
--   AND mm_model.image_price = 0 AND mm_model.second_price = 0;
