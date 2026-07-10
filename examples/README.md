# Examples

These examples use explicit named arguments and are safe to copy into shell scripts.

## Find by title

```bash
chatx find \
  --input ~/Downloads/chatgpt-export.zip \
  --query "Garden Shed"
```

## Search message content

```bash
chatx search \
  --input ~/Downloads/chatgpt-export.zip \
  --query "standing water"
```

## Regex search with JSON output

```bash
chatx grep \
  --input ~/Downloads/chatgpt-export.zip \
  --query 'rakes? and shovels?' \
  --regex
```

## Export one conversation

```bash
chatx export \
  --input ~/Downloads/chatgpt-export.zip \
  --query "Garden Shed Planning" \
  --exact \
  --output garden-shed.md
```

## Export a project

```bash
chatx export-all \
  --input ~/Downloads/chatgpt-export.zip \
  --project "Workshop" \
  --format md \
  --output ./workshop-conversations
```

## Create a bootstrap package

Copy and edit `bootstrap-project.json`, then run:

```bash
chatx bootstrap \
  --input ~/Downloads/chatgpt-export.zip \
  --manifest bootstrap-project.json \
  --output ./bootstrap-package
```

`bootstrap-focused.json` shows explicit conversation selection when project metadata is missing or insufficient.
