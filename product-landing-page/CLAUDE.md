# Aliasly Product Landing Page

## Project Context

This is the static landing page for **Aliasly** - a cross-platform CLI tool for command alias management.

**Main Repository:** https://github.com/Eganathan/aliasly

## File Structure

```
aliasly/                          # Main repo root
├── .github/
│   └── workflows/
│       └── pages.yml             # GitHub Pages deployment workflow
├── product-landing-page/         # This folder
│   ├── index.html                # Main landing page
│   ├── styles.css                # Stylesheet
│   ├── CLAUDE.md                 # This context file
│   └── assets/                   # Images and icons (if any)
└── ...                           # Other repo files
```

## Key Product Features to Highlight

1. **No Prefix Required** - Aliases run directly (e.g., `gs` instead of `al gs`)
2. **Parameterized Commands** - Dynamic values with `{{param}}` syntax
3. **Web UI Configuration** - Visual interface via `al config`
4. **Import/Export** - YAML backup and restore
5. **Cross-Platform** - macOS and Linux support
6. **Single Binary** - No dependencies

## Important Links

- GitHub: https://github.com/Eganathan/aliasly
- Install Script: https://raw.githubusercontent.com/Eganathan/aliasly/refs/heads/master/scripts/install.sh

## Where things are written

Keep each fact in one place and link to it:

- Commands and troubleshooting: the cheatsheet, https://qref.eknath.dev/tools/aliasly/
- Design: https://projects.eknath.dev/projects/aliasly/
- Why use it, and install: this page

## Update Guidelines

- Keep the design minimal and clean
- Ensure install commands are up-to-date with main repo
- Feature list should match GitHub README
- Test all external links before deployment

## Tech Stack

- HTML, CSS and a little JavaScript (copy button, theme switch)
- The header, theme switch, colour tokens and fonts in `css/`, `js/` and `fonts/` are copies of
  `shared/site-theme/` in the Command Center. Do not hand-edit them; copy them again to update.
- No build step required
- Hosted on GitHub Pages

## GitHub Pages Setup

Deployment is automated via GitHub Actions (`/.github/workflows/pages.yml` at repo root).

1. Go to repository Settings > Pages
2. Set source to **"GitHub Actions"**
3. Push changes to `product-landing-page/` folder to trigger deployment
4. Site will be available at `https://eganathan.github.io/aliasly/`

You can also manually trigger deployment via Actions > Deploy Landing Page > Run workflow
