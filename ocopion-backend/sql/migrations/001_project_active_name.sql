-- Run this check before the ALTER. Resolve any returned names before migrating.
SELECT `name`, COUNT(*) AS `projectCount`
FROM `projects`
WHERE `deletedAt` IS NULL
GROUP BY `name`
HAVING COUNT(*) > 1;

ALTER TABLE `projects`
  MODIFY COLUMN `createdBy` bigint NULL DEFAULT NULL COMMENT '创建人用户ID',
  MODIFY COLUMN `updatedBy` bigint NULL DEFAULT NULL COMMENT '更新人用户ID',
  ADD COLUMN `activeNameFlag` tinyint GENERATED ALWAYS AS (CASE WHEN `deletedAt` IS NULL THEN 1 ELSE NULL END) VIRTUAL,
  ADD UNIQUE KEY `uk_projects_active_name` (`name`, `activeNameFlag`);
