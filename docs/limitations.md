# Current Limitations

- Indexing is batch-only; incremental updates require re-running `okapinote index`.
- Results are ranked purely by TF-IDF/BM25; there is no field weighting or metadata filtering yet.
