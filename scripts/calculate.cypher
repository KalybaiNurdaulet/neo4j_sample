
MATCH (c:Component)


OPTIONAL MATCH (dependants)-[:DEPENDS_ON]->(c)
WITH c, count(DISTINCT dependants) AS fanIn


OPTIONAL MATCH (c)-[:DEPENDS_ON]->(dependencies)
WITH c, fanIn, count(DISTINCT dependencies) AS fanOut

// Вычисляем Instability

WITH c, fanIn, fanOut,
     CASE 
        WHEN (fanIn + fanOut) = 0 THEN 0.0 
        ELSE toFloat(fanOut) / (fanIn + fanOut) 
     END AS instability


RETURN 
    c.name AS Component, 
    fanIn AS `Fan-in (Ca)`, 
    fanOut AS `Fan-out (Ce)`, 
    round(instability, 3) AS Instability
ORDER BY Instability ASC;