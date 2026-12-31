SELECT 
  command,
  directory,
  COUNT (*) AS usage_count
FROM logs
WHERE created_at > datetime('now', '-7 days')
  AND (:cmd IS NULL
       OR substr(trim(command), 1, instr(trim(command) || ' ', ' ') - 1) = :cmd)
GROUP BY command, directory
ORDER BY usage_count DESC
LIMIT COALESCE(:max_rows, 10);