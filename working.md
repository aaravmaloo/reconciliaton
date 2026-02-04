# Technical Overview: How the Reconciliation Tool Works

The Reconciliation Tool follows a three-stage process to ensure accurate, order-independent comparison of data: **Normalization**, **Comparison**, and **Visual Reporting**.

---

## 1. Normalization (The "Secret Sauce")

The most critical step is converting files into a **Canonical Format**. This makes the order of lines, rows, or keys irrelevant.

- **For Text Files**: The tool reads every line, removes extra whitespace, and **sorts them alphabetically**. This ensures that "Apple" then "Banana" matches "Banana" then "Apple".
- **For CSV Files**: The tool parses each row as a single unit, then **sorts the rows**. This aligns records even if they were exported in a different sequence.
- **For JSON Files**: The tool deep-traverses the structure. It **sorts all map keys alphabetically** and flattens nested values. This way, `{"a": 1, "b": 2}` and `{"b": 2, "a": 1}` are treated as identical.

---

## 2. Comparison (Alignment)

Once both files are normalized into sorted, predictable lists of strings, the tool performs a line-by-line comparison:

1. **Alignment**: It steps through both lists simultaneously.
2. **Detection**:
   - If values at the same index match, it's a **Match**.
   - If they differ, it's a **Mismatch** (Expected vs Actual).
   - If one list is longer than the other, it identifies **Missing** or **Extra** data points.

---

## 3. Visual Reporting

The final stage translates the technical comparison into a user-friendly CLI output using color coding:

| Status | Color | Meaning |
| :--- | :--- | :--- |
| **MATCH** | Green | Content is identical in both files. |
| **MISMATCH** | Red | Content exists in both but differs (e.g., a price change). |
| **MISSING** | Yellow | Content was found in File 1 but is missing from File 2. |
| **EXTRA** | Cyan | Content exists in File 2 but was not in File 1. |

---

## Implementation Summary

- **Auto-Detection**: The tool looks at file extensions to chose the correct normalizer.
- **Case Sensitivity**: An optional flag allows the user to treat "Apple" and "apple" as the same.
- **Efficiency**: By using internal sorting and stream processing, the tool remains fast even for larger data sets.

