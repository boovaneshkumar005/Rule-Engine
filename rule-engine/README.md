
# Rule Engine in Go (Grule)

## Overview
A **Rule Engine** is a software system that executes business logic in the form of **rules**. Instead of hardcoding complex logic into your application, you define rules separately in a structured format. This allows for better **maintainability**, **flexibility**, and **scalability**.

---

## What is a Rule?
A **rule** is a conditional statement that describes **what should happen when certain conditions are met**. It typically follows the structure:

```

IF \<condition(s)>
THEN \<action(s)>

````

- **Condition (LHS / Left-Hand Side)**: Logical expression that is evaluated against input data (facts).  
- **Action (RHS / Right-Hand Side)**: Operations performed when the condition is true (e.g., applying a discount, updating a field).

### Example:
```grl
rule PremiumDiscount "20% off for premium users" salience 10 {
    when
        User.IsPremium == true && Order.Total > 5000
    then
        Order.Discount = Order.Total * 0.20;
}
````

---

## How to Write Rules

1. **Rule Declaration**

```grl
rule <RuleName> "<Description>" salience <Priority> {
    when
        <Condition>
    then
        <Action>;
}
```

* `RuleName` → unique name for the rule.
* `Description` → human-readable explanation.
* `salience` → priority of rule execution (higher fires first).

2. **Conditions**

* Written using facts and logical operators: `==, !=, >, <, >=, <=, &&, ||`.
* Must evaluate to a boolean.

**Example:**

```grl
User.IsPremium == true && Order.Total > 5000
```

3. **Actions**

* Modify facts or call functions when conditions are true.
* End each statement with a semicolon `;`.

**Example:**

```grl
Order.Discount = Order.Total * 0.20;
```

4. **Facts / Data Context**

* Objects or structs that represent real-world data.
* Must be added to the **data context** in Go before executing the rules.

**Example (Go structs):**

```go
type User struct {
    IsPremium bool
    Age       int
}

type Order struct {
    Total    float64
    Discount float64
}
```

---

## Rule Features

1. **Salience (Priority)**: Determines order of execution. Higher salience → fires first.
2. **Externalized Rules**: Rules can be stored in `.grl` files or DB, allowing dynamic updates.
3. **Agenda / Rule Set**: Collection of rules grouped logically.
4. **Inference Engine**: Evaluates conditions and executes actions; supports forward chaining.
5. **Retract / Stop**: Prevent a rule from firing again or halt execution.
6. **Function Calls**: Bind Go functions to the data context and use them in rules.
7. **Dynamic Updates**: Load new rules at runtime without recompiling.
8. **Maintainability**: Rules are declarative and separate from core application logic.

---

## Advantages of Using a Rule Engine

* **Reduces Binary Size:** Rules are externalized; adding new rules doesn’t increase executable size.
* **Flexible:** Business logic can be updated without touching Go code.
* **Readable & Maintainable:** Easier for developers and business analysts to understand.
* **Scalable:** Add hundreds of rules without complicating code structure.
* **Fewer DB Hits:** Evaluate rules in memory when possible, reducing database queries.

---

## When to Avoid Rule Engines

* Very simple logic (1–2 rules).
* Performance-critical, high-frequency operations.
* When team is not familiar with rule syntax or rule management.

---

## Recommended Folder Structure

```
rule-engine/
│
├── main.go              # Entry point for Go application
├── go.mod
├── go.sum
├── rules/               # Folder containing GRL rule files
│   └── discount_rules.grl
└── README.md
```

---

## Rule Engine Cheat Sheet (Grule)

| Concept                  | Syntax / Example                                                                                                                                                                         | Notes                                                                     |   |      |
| ------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- | - | ---- |
| **Rule Declaration**     | `rule <RuleName> "<Description>" salience <Priority> { ... }`                                                                                                                            | Unique name, description, and priority of execution.                      |   |      |
| **Condition (LHS)**      | `when User.IsPremium == true && Order.Total > 5000`                                                                                                                                      | Logical expression using facts and operators (\`==, !=, >, <, >=, <=, &&, |   | \`). |
| **Action (RHS)**         | `then Order.Discount = Order.Total * 0.20;`                                                                                                                                              | Modify facts or call functions. Must end with `;`.                        |   |      |
| **Salience**             | `salience 10`                                                                                                                                                                            | Higher value → rule fires first.                                          |   |      |
| **Retract / Stop**       | `Retract("RuleName");`                                                                                                                                                                   | Prevent rule from firing again.                                           |   |      |
| **Calling Functions**    | `ApplyCoupon("FOSSIL20");`                                                                                                                                                               | Bind Go functions to data context and call them in rules.                 |   |      |
| **Comments**             | `// single line` <br> `/* multi-line */`                                                                                                                                                 | Helps document rules for readability.                                     |   |      |
| **Example Rule**         | `grl<br>rule PremiumDiscount "20% off for premium users" salience 10 {<br> when<br> User.IsPremium == true && Order.Total > 5000<br> then<br> Order.Discount = Order.Total * 0.20;<br>}` | Realistic example showing condition and action.                           |   |      |
| **Data Context / Facts** | Add structs to the context in Go: <br> `_ = dataCtx.Add("User", user)`                                                                                                                   | Facts represent the input data evaluated by rules.                        |   |      |
| **Rule File**            | `rules/discount_rules.grl`                                                                                                                                                               | Store rules externally for dynamic updates without recompiling.           |   |      |
| **Forward Chaining**     | Automatically re-evaluate rules after actions modify facts                                                                                                                               | Useful for cascading discounts or multi-step decisions.                   |   |      |
| **Grouping / Agenda**    | Multiple rules in a file or KB                                                                                                                                                           | Rules are executed based on salience and order defined by the engine.     |   |      |

---

## Quick Tips

* Keep rules simple and readable.
* Use salience to resolve conflicts.
* Externalize rules to avoid bloating the binary.
* Bind helper functions in Go for reusable logic.
* Comment your rules for clarity.

---

This README provides a **complete guide** for developers and business analysts on how to write, define, and manage rules using **Grule in Go**.

