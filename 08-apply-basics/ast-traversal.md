**Go Statement**

```go
if x > 0 {
	y = x + 1
}
```

**Trace output** (pre/post visits with depth):

```text
 1. pre IfStmt             // d=0: Enter if statement
 2.   pre BinaryExpr       // d=1: Enter condition (x > 0)
 3.     pre Ident          // d=2: Enter 'x'
 4.     post Ident         // d=2: Exit 'x'
 5.     pre BasicLit       // d=2: Enter '0'
 6.     post BasicLit      // d=2: Exit '0'
 7.   post BinaryExpr      // d=1: Exit condition (x > 0)
 8.   pre BlockStmt        // d=1: Enter body { ... }
 9.     pre AssignStmt     // d=2: Enter assignment (y = x + 1); Lhs is walked before Rhs
10.       pre Ident        // d=3: Enter Lhs[0] 'y'
11.       post Ident       // d=3: Exit 'y'
12.       pre BinaryExpr   // d=3: Enter Rhs[0] (x + 1)
13.         pre Ident      // d=4: Enter 'x'
14.         post Ident     // d=4: Exit 'x'
15.         pre BasicLit   // d=4: Enter '1'
16.         post BasicLit  // d=4: Exit '1'
17.       post BinaryExpr  // d=3: Exit Rhs[0] (x + 1)
18.     post AssignStmt   // d=2: Exit assignment
19.   post BlockStmt      // d=1: Exit body { ... }
20. post IfStmt           // d=0: Exit if statement
```

**Mermaid AST diagram** showing field relationships:

```mermaid
graph TD
    If["<b>IfStmt</b> (if ...)<br/><i>1. pre (d=0) | 20. post (d=0)</i>"]

    Cond["<b>BinaryExpr</b> (x &gt; 0)<br/><i>2. pre (d=1) | 7. post (d=1)</i>"]
    CondX["<b>Ident</b> (x)<br/><i>3. pre (d=2) | 4. post (d=2)</i>"]
    CondY["<b>BasicLit</b> (0)<br/><i>5. pre (d=2) | 6. post (d=2)</i>"]

    Body["<b>BlockStmt</b> ({ ... })<br/><i>8. pre (d=1) | 19. post (d=1)</i>"]
    Assign["<b>AssignStmt</b> (y = x + 1)<br/><i>9. pre (d=2) | 18. post (d=2)</i>"]

    Lhs["<b>Ident</b> (y)<br/><i>10. pre (d=3) | 11. post (d=3)</i>"]
    Rhs["<b>BinaryExpr</b> (x + 1)<br/><i>12. pre (d=3) | 17. post (d=3)</i>"]

    RhsX["<b>Ident</b> (x)<br/><i>13. pre (d=4) | 14. post (d=4)</i>"]
    RhsY["<b>BasicLit</b> (1)<br/><i>15. pre (d=4) | 16. post (d=4)</i>"]

    If -- "Cond" --> Cond
    If -- "Body" --> Body

    Cond -- "X" --> CondX
    Cond -- "Y" --> CondY

    Body -- "List[0]" --> Assign
    Assign -- "Lhs[0]" --> Lhs
    Assign -- "Rhs[0]" --> Rhs

    Lhs ~~~ Rhs

    Rhs -- "X" --> RhsX
    Rhs -- "Y" --> RhsY

    style If fill:#e1f5fe,stroke:#0288d1,stroke-width:2px,color:#000
    style Cond fill:#fff3e0,stroke:#f57c00,stroke-width:2px,color:#000
    style Body fill:#fff3e0,stroke:#f57c00,stroke-width:2px,color:#000
    style Assign fill:#f3e5f5,stroke:#7b1fa2,stroke-width:2px,color:#000
    style Rhs fill:#e8f5e9,stroke:#388e3c,stroke-width:2px,color:#000
    style Lhs fill:#f5f5f5,stroke:#9e9e9e,stroke-width:2px,color:#000
    style CondX fill:#f5f5f5,stroke:#9e9e9e,stroke-width:2px,color:#000
    style CondY fill:#f5f5f5,stroke:#9e9e9e,stroke-width:2px,color:#000
    style RhsX fill:#f5f5f5,stroke:#9e9e9e,stroke-width:2px,color:#000
    style RhsY fill:#f5f5f5,stroke:#9e9e9e,stroke-width:2px,color:#000
```
