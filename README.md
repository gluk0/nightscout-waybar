# nightscout-ops

A lightweight CLI tool written in Go to fetch and display blood sugar data from Nightscout API for use in status bars.

## Installation

```bash
git clone 
cd nightscout-ops
make build
sudo make install
```

```bash
export NIGHTSCOUT_URL=https://your-nightscout.herokuapp.com
export NIGHTSCOUT_API_SECRET=your-api-secret  # If required
export NIGHTSCOUT_UNITS=mg/dL                 # or mmol/L
export NIGHTSCOUT_LOW_THRESHOLD=70
export NIGHTSCOUT_HIGH_THRESHOLD=180
```

## Usage

```bash
# Plain text output
nightscout-ops
# Output: 120 mg/dL →

# JSON output for status bars
nightscout-ops --json
# Output: {"text":"120 mg/dL →","tooltip":"Blood Sugar: 120 mg/dL\nTrend: Flat\nUpdated: 2 min ago","class":"normal"}
```

## Waybar Integration

Add to `~/.config/waybar/config`:

```json
"custom/bloodsugar": {
    "exec": "/path/to/nightscout-ops/run-nightscout.sh",
    "interval": 300,
    "format": "<span color='#888888'>󰓙</span> {}"
}
```

Add styling to `~/.config/waybar/style.css`:

```css
#custom-bloodsugar {
    padding: 4px 12px;
    margin: 0 3px;
    background-color: #2e262a;
    border: 1px solid #3d2e35;
    border-radius: 6px;
}
```

## Output Format

Plain text:

```texttext
120 mg/dL →
```

JSON for status bars:

```json
{
    "text": "120 mg/dL →",
    "tooltip": "Blood Sugar: 120 mg/dL\nTrend: Flat\nUpdated: 2 min ago",
    "class": "normal"
}
```

CSS Classes:

- `normal` - Glucose in target range
- `warning` - Glucose above high threshold
- `critical` - Glucose below low threshold
- `error` - API error or no data

Trend Arrows:

- `⇈` DoubleUp
- `↑` SingleUp
- `↗` FortyFiveUp
- `→` Flat
- `↘` FortyFiveDown
- `↓` SingleDown
- `⇊` DoubleDown

## Development

```bash
make run        # Run without building
make run-json   # Run with JSON output
make fmt        # Format code
make clean      # Clean build artifacts
```

## Troubleshooting

If NIGHTSCOUT_URL is not set:

```bash
export NIGHTSCOUT_URL=https://your-nightscout.herokuapp.com
```

Verify API connectivity:

```bash
curl $NIGHTSCOUT_URL/api/v1/entries.json?count=1
```

Check that:

- Nightscout instance is accessible
- API_SECRET is correct if required
- Nightscout is receiving CGM data
