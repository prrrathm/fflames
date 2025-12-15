# FFlames Web Client

A modern HTMX-powered web client with Tailwind CSS for the FFlames messaging application.

## Features

- **HTMX**: Dynamic updates without writing JavaScript
- **Tailwind CSS**: Utility-first styling via standalone CLI (no Node.js!)
- **Template-based**: Server-rendered HTML templates
- **Real-time Messaging**: Post and view messages instantly
- **Auto-load**: Messages load automatically on page load
- **Modern UI**: Clean design with smooth animations
- **Responsive**: Works on all screen sizes
- **SEO Ready**: Includes sitemap and robots.txt
- **No Node.js Required**: Uses standalone Tailwind binary

## Project Structure

```
apps/client/
├── templates/              # HTML templates
│   ├── layout.html        # Base layout with HTMX & Tailwind config
│   ├── pages/             # Page templates
│   │   └── home.html      # Home page
│   └── partials/          # Reusable components
│       ├── message-form.html    # Message input form
│       ├── messages-list.html   # Messages container
│       └── refresh-button.html  # Refresh button
├── static/                # Static assets
│   ├── css/              # Compiled CSS
│   │   └── styles.css    # Generated Tailwind CSS
│   ├── js/               # JavaScript files (if any)
│   ├── favicon.ico       # Site favicon
│   ├── robots.txt        # Search engine rules
│   └── sitemap.xml       # SEO sitemap
├── bin/                  # Downloaded binaries
│   └── tailwindcss       # Standalone Tailwind CLI
├── input.css             # Tailwind source file
├── tailwind.config.js    # Tailwind configuration
├── Makefile              # Build commands
├── CONTRIBUTING.md       # Contribution guidelines
└── README.md             # This file
```

## Quick Start

### Prerequisites
- Make
- curl (for downloading Tailwind CSS)
- **No Node.js required!**

### Installation

From the monorepo root:
```bash
make setup
```

Or manually:
```bash
cd apps/client
make install-tailwind
```

### Development

Watch and recompile CSS on changes:
```bash
# From monorepo root
make dev-client

# Or from apps/client
cd apps/client
make dev
```

### Building for Production

Build minified CSS:
```bash
# From monorepo root
make build

# Or from apps/client
cd apps/client
make build
```

## Development Commands

All commands from `apps/client/` directory:

```bash
make help              # Show all available commands
make install-tailwind  # Download standalone Tailwind CLI
make dev               # Watch and compile CSS
make build             # Build production CSS (minified)
make clean             # Remove generated CSS
```

From monorepo root:

```bash
make dev-client    # Watch and compile CSS
make build         # Build everything (CSS + server)
```

## Template System

Templates are rendered by the Go server using `html/template`.

### Template Structure

```
templates/
├── layout.html       # Base HTML structure
├── pages/           # Full page templates
│   └── home.html   # Define page-specific content
└── partials/        # Reusable components
    └── *.html      # Small, focused components
```

### Template Syntax

Templates use Go's template syntax:

```html
{{define "home.html"}}
<!doctype html>
<html>
  <head>
    <title>{{.Title}} - FFlames</title>
    <link rel="stylesheet" href="/static/css/styles.css">
  </head>
  <body>
    {{template "message-form.html"}}
    {{template "messages-list.html"}}
  </body>
</html>
{{end}}
```

### Creating a New Template

1. Create file in appropriate directory:
   - Full page: `templates/pages/your-page.html`
   - Component: `templates/partials/your-component.html`

2. Define the template:
   ```html
   {{define "your-page.html"}}
   <!-- Your HTML here -->
   {{end}}
   ```

3. Use Tailwind utility classes for styling

4. Rebuild CSS if you added new classes:
   ```bash
   make build
   ```

## Tailwind CSS

The project uses **standalone Tailwind CSS CLI** (no Node.js needed).

### Configuration

Edit `tailwind.config.js`:

```javascript
module.exports = {
  content: [
    "./templates/**/*.html",
    "./static/**/*.js"
  ],
  theme: {
    extend: {
      colors: {
        primary: "#667eea",     // Purple
        secondary: "#764ba2",   // Dark purple
      },
    },
  },
}
```

### Custom Styles

Add custom CSS to `input.css`:

```css
@tailwind base;
@tailwind components;
@tailwind utilities;

/* Custom animations */
@keyframes slideIn {
  from {
    opacity: 0;
    transform: translateY(-10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.message {
  animation: slideIn 0.3s ease-out;
}
```

### Using Tailwind Classes

```html
<div class="max-w-4xl mx-auto bg-white rounded-xl shadow-2xl p-8">
  <h1 class="text-4xl font-bold text-gray-800 mb-4">
    Hello, FFlames!
  </h1>
</div>
```

### Rebuilding CSS

After changing templates or custom CSS:

```bash
make dev    # Development (watch mode)
make build  # Production (minified)
```

## HTMX Features

The client uses HTMX for dynamic interactions without JavaScript.

### Used Attributes

- `hx-get` - Fetch content via GET request
- `hx-post` - Send data via POST request
- `hx-target` - Specify where to insert response
- `hx-swap` - Control how content is swapped
- `hx-trigger` - Define when request fires
- `hx-on::after-request` - Run code after request

### Examples

**Auto-load content:**
```html
<div hx-get="/htmx/messages"
     hx-trigger="load"
     hx-swap="innerHTML">
  <!-- Content loads on page load -->
</div>
```

**Form submission:**
```html
<form hx-post="/htmx/add-message"
      hx-target="#messages"
      hx-swap="beforeend"
      hx-on::after-request="this.reset()">
  <input name="message" required>
  <button type="submit">Send</button>
</form>
```

## Static Assets

Static files are served from `/static/` path:

- CSS: `/static/css/styles.css`
- JS: `/static/js/*.js`
- Images: `/static/images/*`
- Other: `/static/*`

### Adding Static Files

1. Place file in appropriate `static/` subdirectory
2. Reference in templates:
   ```html
   <link rel="stylesheet" href="/static/css/styles.css">
   <script src="/static/js/app.js"></script>
   <img src="/static/images/logo.png" alt="Logo">
   ```

## SEO

### Sitemap

Edit `static/sitemap.xml`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url>
    <loc>http://localhost:8080/</loc>
    <lastmod>2025-01-01</lastmod>
    <changefreq>daily</changefreq>
    <priority>1.0</priority>
  </url>
</urlset>
```

### Robots.txt

Edit `static/robots.txt`:

```
User-agent: *
Allow: /

Sitemap: http://localhost:8080/static/sitemap.xml
```

## Customization

### Changing Colors

1. Edit `tailwind.config.js`:
   ```javascript
   colors: {
     primary: "#your-color",
     secondary: "#your-color",
   }
   ```

2. Rebuild CSS:
   ```bash
   make build
   ```

### Changing Layout

Edit `templates/layout.html` to modify:
- Page structure
- Common elements (header, footer)
- Meta tags
- Script imports

### Adding Pages

1. Create template: `templates/pages/about.html`
2. Add controller in `apps/server/controllers/page_controller.go`
3. Add route in `apps/server/routes/routes.go`
4. Update navigation in templates

## Running the Application

The client is served by the Go server:

```bash
# From monorepo root
make dev-server

# Open browser
open http://localhost:8080
```

## Troubleshooting

### CSS not updating

1. Rebuild CSS:
   ```bash
   make build
   ```

2. Hard refresh browser: `Cmd+Shift+R` (Mac) or `Ctrl+F5` (Windows)

3. Check Tailwind config `content` paths include your templates

### Tailwind CLI not found

Download it:
```bash
make install-tailwind
```

Verify installation:
```bash
./bin/tailwindcss --help
```

### Template not rendering

Check:
1. Template is defined with `{{define "name.html"}}`
2. Template is referenced correctly in server code
3. Server templates directory is correct in `.env`
4. Template uses correct Go template syntax

### HTMX not working

Check:
1. HTMX is loaded in layout.html:
   ```html
   <script src="https://unpkg.com/htmx.org@1.9.10"></script>
   ```
2. Attributes are spelled correctly (`hx-get`, not `data-hx-get`)
3. Server endpoint exists and returns HTML
4. Check browser console for errors

## Browser Support

- Chrome/Edge: Latest 2 versions
- Firefox: Latest 2 versions
- Safari: Latest 2 versions
- Mobile browsers: iOS Safari, Chrome Android

## Performance

- Minified CSS: ~7-10 KB gzipped
- Zero JavaScript (except HTMX ~15 KB)
- Server-side rendering for fast initial load
- Static assets cached by browser

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development guidelines.

## License

MIT
