# ninja-crm-wtfutil-module

A native Go [`wtfutil`](https://wtfutil.com) module for [NinjaCRM](https://github.com/leouofa/ninja-crm) that displays lead counts grouped by category and stage.

## Environment Variable

Set `NINJACRM_REMOTE_URL` to the base URL of your NinjaCRM instance:

```bash
export NINJACRM_REMOTE_URL="http://localhost:3000"
```

The API request is unauthenticated and defaults to `GET {NINJACRM_REMOTE_URL}/api/v1/leads`.

## Expected JSON Format

```json
[
  { "category": "Enterprise", "stage": "Qualified" },
  { "category": "Enterprise", "stage": "Won" },
  { "category": "SMB", "stage": "New" }
]
```

Empty `category` or `stage` values are grouped under `Uncategorized` and `Unstaged`.

## Installing into `wtfutil`

1. Copy the `ninjacrm/` directory into `<wtfutil>/modules/ninjacrm`.
2. Register the module in `<wtfutil>/app/widget_maker.go`:
   - Import `github.com/wtfutil/wtf/modules/ninjacrm`
   - Add:
     ```go
     case "ninjacrm":
         settings := ninjacrm.NewSettingsFromYAML(name, moduleConfig, config)
         widget = ninjacrm.NewWidget(tviewApp, redrawChan, pages, settings)
     ```
3. Rebuild `wtfutil`.

## Configuration (`~/.config/wtf/config.yml`)

```yaml
wtf:
  mods:
    ninjacrm:
      enabled: true
      endpoint: /api/v1/leads # optional, defaults to /api/v1/leads
      position:
        top: 0
        left: 0
        height: 2
        width: 2
      refreshInterval: 60
      title: "NinjaCRM"
```

## Testing

The API client and aggregation logic have no external dependencies and can be tested standalone:

```bash
go test -v ./ninjacrm/client.go ./ninjacrm/client_test.go
```
