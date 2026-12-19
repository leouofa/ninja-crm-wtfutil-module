# ninja-crm-wtfutil-module

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go&logoColor=white)
![wtfutil Module](https://img.shields.io/badge/wtfutil-module-blueviolet?style=flat)
![Zero External Client Deps](https://img.shields.io/badge/client%20deps-0-brightgreen?style=flat)

A native Go [`wtfutil`](https://wtfutil.com) terminal dashboard widget for [NinjaCRM](https://github.com/leouofa/ninja-crm) that surfaces real-time lead counts grouped by category and pipeline stage—right inside your terminal.

```text
╭─ NinjaCRM ───────────────╮
│ Total Leads: 12          │
│                          │
│ Enterprise (7)           │
│   ├─ Qualified: 4        │
│   └─ Won: 3              │
│                          │
│ SMB (5)                  │
│   ├─ New: 3              │
│   └─ Contacted: 2        │
╰──────────────────────────╯
```

> *Tip: Replace the block above with a live terminal screenshot once captured (e.g., `![NinjaCRM widget in wtfutil](docs/screenshot.png)`).*

## Key Features & Engineering Highlights

- **Concurrent API Fetching:** Fetches leads and category metadata in parallel (`sync.WaitGroup`) whenever the cache needs refreshing, keeping dashboard redraws fast.
- **Thread-Safe Category Caching:** Uses a mutex-guarded 5-minute TTL cache (`sync.Mutex`) to avoid redundant category lookups on every refresh cycle.
- **Zero-Dependency Core Client:** The HTTP client and aggregation logic in `ninjacrm/client.go` rely purely on the Go standard library, making them portable and independently testable.
- **Resilient Grouping:** Gracefully handles missing or empty `category` and `stage` values by bucketing them under `Uncategorized` and `Unstaged`.
- **Clear Tree-Style UI:** Renders hierarchical category/stage breakdowns with color-coded counts and inline error reporting using `tview` formatting.

## Quick Start

### 1. Set Your NinjaCRM URL

Point `NINJACRM_REMOTE_URL` to the base URL of your running NinjaCRM instance:

```bash
export NINJACRM_REMOTE_URL="http://localhost:3000"
```

Requests are unauthenticated and default to `GET {NINJACRM_REMOTE_URL}/api/v1/leads` (with category metadata fetched from `/api/v1/categories`).

### 2. Install into `wtfutil`

#### Automated (Recommended)

Use the included install script to sync the module, verify registration, run tests, and rebuild `wtf`:

```bash
./scripts/install-into-wtfutil.sh /path/to/your/wtfutil
```

*(If omitted, the script defaults to `/Users/leonid/src/wtfutil`.)*

#### Manual Installation

1. Copy the `ninjacrm/` directory into `<wtfutil>/modules/ninjacrm`.
2. Register the module in `<wtfutil>/app/widget_maker.go`:
   - Import `github.com/wtfutil/wtf/modules/ninjacrm`
   - Add the widget case:
     ```go
     case "ninjacrm":
         settings := ninjacrm.NewSettingsFromYAML(name, moduleConfig, config)
         widget = ninjacrm.NewWidget(tviewApp, redrawChan, pages, settings)
     ```
3. Rebuild and install `wtfutil`.

### 3. Configure `wtfutil` (`~/.config/wtf/config.yml`)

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

## Expected API Response

```json
[
  { "category": "Enterprise", "stage": "Qualified" },
  { "category": "Enterprise", "stage": "Won" },
  { "category": "SMB", "stage": "New" }
]
```

Empty `category` or `stage` values are automatically grouped under `Uncategorized` and `Unstaged`.

## Testing

Run the standalone unit tests for the API client and aggregation logic without needing `wtfutil` or external dependencies:

```bash
go test -v ./ninjacrm/client.go ./ninjacrm/client_test.go
```
