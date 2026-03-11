# Global Student Portal - Dependency Analysis

This project visualizes the dependency graph of a student portal and calculates stability metrics using Neo4j, based on "Clean Architecture" by Robert Martin.

## Stability Metrics Definitions
- **Fan-in**: Incoming dependencies (number of components that depend on this one).
- **Fan-out**: Outgoing dependencies (number of components this one depends on).
- **I (Instability)**: $I = FanOut / (FanIn + FanOut)$.
  - $I = 0$: Highly stable.
  - $I = 1$: Highly unstable.

## Stability Metrics Table

Результаты анализа стабильности: \n
| Component           || Fan-in (Ca)  || Fan-out (Ce)  || Instability (I)  ||\n
| :---                || :--:         || :--:          || :--:             ||\n
| Shared Library      || 4            || 0             || 0.000            ||\n
| Student Service     || 2            || 1             || 0.333            ||\n
| Course Service      || 2            || 1             || 0.333            ||\n
| Auth Service        || 1            || 1             || 0.500            ||\n
| Enrollment Service  || 2            || 3             || 0.600            ||\n
| API Gateway         || 0            || 4             || 1.000            ||\n
| Payment Service     || 0            || 1             || 1.000            ||\n

## How to run
1. Start Neo4j: `docker-compose up -d`
2. Open Browser: `http://localhost:7474` (Login: neo4j / password123)
3. Run script from `scripts/init_graph.cypher` to create data.
4. Run query from `scripts/calculate.cypher` to get metrics.
