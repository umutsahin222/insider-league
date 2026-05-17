# Faydalı SQL Sorguları

Aşağıdaki sorgular gözlem/raporlama için kullanılabilir. Uygulama tablo hesabını Go tarafında yapıyor, ama Premier League sıralaması saf SQL ile de üretilebilir.

## 1. Tüm takımlar ve güçleri

```sql
SELECT id, name, strength FROM teams ORDER BY strength DESC;
```

## 2. Bir ligin tüm fixture'ı (haftaya göre)

```sql
SELECT m.week,
       ht.name AS home, at.name AS away,
       m.home_goals, m.away_goals, m.played
FROM matches m
JOIN teams ht ON ht.id = m.home_team_id
JOIN teams at ON at.id = m.away_team_id
WHERE m.league_id = $1
ORDER BY m.week, m.id;
```

## 3. Bir haftanın sonuçları

```sql
SELECT ht.name || ' ' || m.home_goals || ' - ' || m.away_goals || ' ' || at.name AS result
FROM matches m
JOIN teams ht ON ht.id = m.home_team_id
JOIN teams at ON at.id = m.away_team_id
WHERE m.league_id = $1 AND m.week = $2 AND m.played
ORDER BY m.id;
```

## 4. Premier League sıralı lig tablosu (saf SQL)

```sql
WITH played AS (
    SELECT * FROM matches WHERE league_id = $1 AND played
),
team_results AS (
    SELECT home_team_id AS team_id, home_goals AS gf, away_goals AS ga
      FROM played
    UNION ALL
    SELECT away_team_id, away_goals, home_goals FROM played
)
SELECT t.id, t.name,
       COUNT(*)                                                       AS played,
       SUM(CASE WHEN tr.gf >  tr.ga THEN 1 ELSE 0 END)                 AS won,
       SUM(CASE WHEN tr.gf =  tr.ga THEN 1 ELSE 0 END)                 AS drawn,
       SUM(CASE WHEN tr.gf <  tr.ga THEN 1 ELSE 0 END)                 AS lost,
       COALESCE(SUM(tr.gf), 0)                                         AS goals_for,
       COALESCE(SUM(tr.ga), 0)                                         AS goals_against,
       COALESCE(SUM(tr.gf - tr.ga), 0)                                 AS goal_difference,
       SUM(CASE WHEN tr.gf >  tr.ga THEN 3
                WHEN tr.gf =  tr.ga THEN 1 ELSE 0 END)                 AS points
FROM teams t
LEFT JOIN team_results tr ON tr.team_id = t.id
GROUP BY t.id, t.name
ORDER BY points DESC, goal_difference DESC, goals_for DESC, t.name ASC;
```

## 5. Oynanmamış maçların sayısı

```sql
SELECT COUNT(*) FROM matches WHERE league_id = $1 AND NOT played;
```

## 6. Bir maçın skorunu manuel düzenleme

```sql
UPDATE matches
SET home_goals = $2, away_goals = $3, played = TRUE
WHERE id = $1;
```

## 7. Bir lig için kalan haftalar

```sql
SELECT total_weeks - current_week AS weeks_left
FROM leagues WHERE id = $1;
```
