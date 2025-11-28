# Tokenization & Phrase Queries

- Tokenization lowercases, keeps Unicode letters/digits, and preserves linking apostrophes (`rock'n'roll` → `rocknroll`).
- Stopwords are removed before indexing/searching.
- Tokens are lemmatized (irregular plurals, verb forms) and then stemmed with the Porter algorithm so "running," "runs," and "ran" all match.
- Quoted phrases in queries are tracked alongside individual terms; search results are filtered to ensure every requested phrase occurs as a contiguous sequence of normalized tokens.
