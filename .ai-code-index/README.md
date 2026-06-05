# CloudPSI Local Code Index

This directory contains local, repeatable code-search helpers. It does not use remote memory, remote vector stores, or paid indexing services.

## Build Or Refresh

```bash
.ai-code-index/reindex.sh
```

Generated data is written to:

- `.ai-code-index/index/` for Zoekt shards
- `.ai-code-index/tags` for Universal Ctags symbols

These generated files should stay out of source control.

## Search Text With Zoekt

```bash
.ai-code-index/search.sh "query"
.ai-code-index/search.sh "RegisterAuthRoutes file:go"
.ai-code-index/search.sh "useAuth file:ts"
```

Zoekt query syntax supports filters such as `file:`, `-file:`, and symbol search via direct `zoekt` options.

## Search Code Shape With ast-grep

```bash
.ai-code-index/struct-search.sh typescript 'console.log($$$)' ui/src
.ai-code-index/struct-search.sh go 'if err != nil { $$$ }' backend
```

## Search Symbols With Ctags

```bash
.ai-code-index/symbols.sh
.ai-code-index/symbols.sh NewApplication
```
