---
title: hxlog top
parent: Commands
nav_order: 3
---

## `hxlog top`

Lists your most-used commands from the last 7 days, most frequent first. Shows up to 10 results.

![hxlog top terminal mockup]({{ '/public/hxlog_top_mockup.jpeg' | relative_url }})

```sh
hxlog top [command]
```

| Argument  | Description                                                   |
| --------- | ------------------------------------------------------------- |
| `command` | Optional. Only include commands whose first word matches this |

Examples:

```sh
hxlog top       # all commands
hxlog top ssh   # only ssh commands
```