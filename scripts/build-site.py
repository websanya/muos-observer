#!/usr/bin/env python3
"""Generate pre-rendered static EN/RU HTML, JSON-LD @graph, sitemap.xml, llms.txt, 404.html,
and Markdown mirrors for the muos-observer landing page from the single source of truth in site/app.js.

Usage:
  python3 scripts/build-site.py          # write generated static files into site/
  python3 scripts/build-site.py --check  # verify site/ matches generated output and hygiene rules
"""
from __future__ import annotations

import argparse
import html
import json
import re
import subprocess
import sys
from pathlib import Path

try:
    import yaml  # type: ignore
except ImportError:
    yaml = None

REPO_ROOT = Path(__file__).resolve().parent.parent
SITE_DIR = REPO_ROOT / "site"
APP_JS = SITE_DIR / "app.js"
CHANGELOG_MD = REPO_ROOT / "CHANGELOG.md"

ORIGIN = "https://websanya.github.io/"
ORIGIN_RU = "https://websanya.github.io/ru/"
BASE_URL = "https://websanya.github.io/muos-observer/"
RU_URL = "https://websanya.github.io/muos-observer/ru/"
NEORETRO_URL = "https://websanya.github.io/muos-neoretro/"
NEORETRO_RU_URL = "https://websanya.github.io/muos-neoretro/ru/"
PERSON_ID = "https://websanya.ru/#/schema/person/d2396e7429f1981ab0b746873ae3a117"
EXTERNAL_PROFILES = [
    "https://github.com/websanya",
    "https://t.me/websanya",
    "https://habr.com/ru/users/websanya/",
    "https://contacts.usetech.ru/websanya/",
]
REL_ME_PROFILES = ["https://websanya.ru/", *EXTERNAL_PROFILES]
PUBLISHED_DATE = "2026-12-04"

# Strict CSP compatible with self-hosted WOFF2 fonts and SVG->Blob->Canvas PNG export.
CSP_POLICY = (
    "default-src 'self'; "
    "script-src 'self'; "
    "style-src 'self'; "
    "font-src 'self'; "
    "img-src 'self' data: blob:; "
    "object-src 'none'; "
    "base-uri 'self'; "
    "form-action 'none';"
)

CSP_POLICY_404 = (
    "default-src 'self'; "
    "script-src 'self'; "
    "style-src 'self'; "
    "font-src 'self'; "
    "img-src 'self'; "
    "object-src 'none'; "
    "base-uri 'self'; "
    "form-action 'none';"
)

YAML_SNIPPET_KEYS = ("stackHa", "stackPrometheusYaml", "stackZabbix", "stackPushLoki")


def extract_site_data() -> dict:
    src = APP_JS.read_text(encoding="utf-8")
    start_marker = "/* __SITE_DATA_START__ */"
    end_marker = "/* __SITE_DATA_END__ */"
    s_idx = src.find(start_marker)
    e_idx = src.find(end_marker)
    if s_idx < 0 or e_idx < 0 or e_idx <= s_idx:
        raise RuntimeError("Missing __SITE_DATA_START__ / __SITE_DATA_END__ markers in site/app.js")
    data_block = src[s_idx + len(start_marker) : e_idx]
    node_script = (
        data_block
        + "\nprocess.stdout.write(JSON.stringify({"
        + "RELEASE, ECOSYSTEM_LINKS, LOCALIZED_DOC_LINKS, WRAPPED_DATA, PROMETHEUS_SAMPLES, CODE_SNIPPETS, STACK_SNIPPET_MAP, COPY"
        + "}));\n"
    )
    raw = subprocess.check_output(["node"], input=node_script, text=True)
    return json.loads(raw)


def e(val: str) -> str:
    return html.escape(str(val), quote=True)


def plain_md(val: str) -> str:
    return str(val).replace("\u00a0", " ").replace("\u202f", " ")


def build_json_ld(data: dict, lang: str) -> str:
    d = data["COPY"][lang]
    seo = d["seo"]
    rel = data["RELEASE"]
    eco = {**data["ECOSYSTEM_LINKS"], **data["LOCALIZED_DOC_LINKS"][lang]}
    is_ru = lang == "ru"
    page_url = RU_URL if is_ru else BASE_URL
    og_img = f"{BASE_URL}og-image-ru.png" if is_ru else f"{BASE_URL}og-image.png"
    neo_link = NEORETRO_RU_URL if is_ru else NEORETRO_URL

    person_name = "Александр Гончаров" if is_ru else "Alexander Goncharov"
    all_names = ["websanya", "Александр Гончаров", "Alexander Goncharov", "Вебсаня"]
    alt_names = [n for n in all_names if n != person_name]
    hub_url = ORIGIN_RU if is_ru else ORIGIN
    hub_name = "Открытые проекты websanya" if is_ru else "websanya Open Source"

    graph = {
        "@context": "https://schema.org",
        "@graph": [
            {
                "@type": "Person",
                "@id": PERSON_ID,
                "name": person_name,
                "alternateName": alt_names,
                "url": "https://websanya.ru/",
                "sameAs": EXTERNAL_PROFILES,
            },
            {
                "@type": "WebPage",
                "@id": f"{page_url}#webpage",
                "url": page_url,
                "name": plain_md(d["meta"]["title"]),
                "description": plain_md(d["meta"]["description"]),
                "inLanguage": "ru" if is_ru else "en",
                "datePublished": PUBLISHED_DATE,
                "dateModified": rel["date"],
                "isPartOf": {"@id": f"{ORIGIN}#website"},
                "breadcrumb": {"@id": f"{page_url}#breadcrumb"},
                "mainEntity": {"@id": f"{BASE_URL}#software"},
                "author": {"@id": PERSON_ID},
                "relatedLink": [neo_link, "https://websanya.ru/"],
                "primaryImageOfPage": {
                    "@type": "ImageObject",
                    "url": og_img,
                    "width": 1200,
                    "height": 630,
                },
            },
            {
                "@type": "BreadcrumbList",
                "@id": f"{page_url}#breadcrumb",
                "itemListElement": [
                    {
                        "@type": "ListItem",
                        "position": 1,
                        "name": hub_name,
                        "item": hub_url,
                    },
                    {
                        "@type": "ListItem",
                        "position": 2,
                        "name": "muos-observer",
                        "item": page_url,
                    },
                ],
            },
            {
                "@type": ["SoftwareApplication", "SoftwareSourceCode"],
                "@id": f"{BASE_URL}#software",
                "name": "muos-observer",
                "description": plain_md(seo["swDesc"]),
                "url": BASE_URL,
                "applicationCategory": "DeveloperApplication",
                "applicationSubCategory": plain_md(seo["subCategory"]),
                "operatingSystem": plain_md(seo["os"]),
                "softwareVersion": rel["version"],
                "datePublished": PUBLISHED_DATE,
                "dateModified": rel["date"],
                "license": eco["licenseUrl"],
                "codeRepository": eco["repoUrl"],
                "programmingLanguage": "Go",
                "downloadUrl": eco["releaseUrl"],
                "installUrl": f"{page_url}#start",
                "softwareRequirements": plain_md(seo["swReq"]),
                "softwareHelp": {"@type": "WebPage", "url": eco["docsArchUrl"]},
                "author": {"@id": PERSON_ID},
                "offers": {"@type": "Offer", "price": "0", "priceCurrency": "USD"},
                "screenshot": [
                    f"{BASE_URL}assets/wrapped-preview-rg40xxh.webp",
                    og_img,
                ],
                "featureList": [plain_md(x) for x in seo["swFeatures"]],
                "mentions": {"@id": f"{NEORETRO_URL}#software"},
            },
            {
                "@type": "HowTo",
                "@id": f"{page_url}#howto-start",
                "name": plain_md(d["start"]["title"]),
                "description": plain_md(d["start"]["subhead"]),
                "inLanguage": "ru" if is_ru else "en",
                "step": [
                    {
                        "@type": "HowToStep",
                        "position": 1,
                        "name": plain_md(d["start"]["step1"]["title"]),
                        "text": plain_md(d["start"]["step1"]["tabs"]["docker"]["summary"]),
                    },
                    {
                        "@type": "HowToStep",
                        "position": 2,
                        "name": plain_md(d["start"]["step2"]["title"]),
                        "text": plain_md(d["start"]["step2"]["tabs"]["lan"]["summary"]),
                    },
                ],
            },
            {
                "@type": "FAQPage",
                "@id": f"{page_url}#faq",
                "inLanguage": "ru" if is_ru else "en",
                "mainEntity": [
                    {
                        "@type": "Question",
                        "name": plain_md(it["q"]),
                        "acceptedAnswer": {"@type": "Answer", "text": plain_md(it["a"])},
                    }
                    for it in d["hardwareAndFaq"]["faqItems"]
                ],
            },
        ],
    }
    return json.dumps(graph, ensure_ascii=False, indent=2).replace("<", "\\u003c")


def render_copy_btn(copy_key: str, copy_label: str) -> str:
    return (
        f'<button type="button" class="btn-copy" data-copy-key="{e(copy_key)}">\n'
        '                      <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="square" aria-hidden="true">\n'
        '                        <rect x="5" y="5" width="9" height="9" rx="1"/>\n'
        '                        <path d="M3 11H2V2h9v1"/>\n'
        '                      </svg>\n'
        f'                      <span class="copy-label">{e(copy_label)}</span>\n'
        '                    </button>'
    )


def build_html(data: dict, lang: str) -> str:
    is_ru = lang == "ru"
    d = data["COPY"][lang]
    a11y = d["a11y"]
    seo = d["seo"]
    eco = {**data["ECOSYSTEM_LINKS"], **data["LOCALIZED_DOC_LINKS"][lang]}
    snippets = data["CODE_SNIPPETS"]
    prom_awake = data["PROMETHEUS_SAMPLES"]["awake"]
    prefix = "../" if is_ru else ""
    page_url = RU_URL if is_ru else BASE_URL
    md_url = f"{RU_URL}index.md" if is_ru else f"{BASE_URL}index.md"
    og_img = f"{BASE_URL}og-image-ru.png" if is_ru else f"{BASE_URL}og-image.png"
    og_locale = "ru_RU" if is_ru else "en_US"
    og_locale_alt = "en_US" if is_ru else "ru_RU"

    lang_nav = (
        '<a class="seg-btn" href="../" hreflang="en" lang="en">EN</a>\n'
        '          <a class="seg-btn" href="./" aria-current="page">RU</a>'
        if is_ru
        else '<a class="seg-btn" href="./" aria-current="page">EN</a>\n'
        '          <a class="seg-btn" href="ru/" hreflang="ru" lang="ru">RU</a>'
    )
    rel_me_tags = "\n".join(f'  <link rel="me" href="{u}">' for u in REL_ME_PROFILES)
    meta_title = plain_md(d["meta"]["title"])
    meta_desc = plain_md(d["meta"]["description"])

    # Initial card summary text (matches RG 40XX H / All time preloaded WebP)
    init_card = data["WRAPPED_DATA"]["rg40xxh"]["all"]
    init_card_summary = (
        d["wrappedPlayground"]["summaryTpl"]
        .replace("{device}", init_card["deviceLabel"])
        .replace("{period}", init_card["periodLabel"])
        .replace("{hours}", init_card["totalHours"])
        .replace("{titles}", str(init_card["totalTitles"]))
        .replace("{topGame}", init_card["topGameName"])
        .replace("{drain}", init_card["sleepDrain"])
    )

    # Pre-rendered hero fact chips
    hero_facts_html = "\n".join(
        f'            <li class="fact-chip{" chip-jade" if idx == 0 else ""}">{e(f)}</li>'
        for idx, f in enumerate(d["hero"]["facts"])
    )

    # Pre-rendered Prometheus awake sample lines with real newlines for copy/readability
    prom_html = "\n".join(
        f'<span class="prom-line{" " + line["cls"] if line.get("cls") else ""}">{e(line["text"])}</span>'
        for line in prom_awake
    )
    metrics_awake_count = f"{len(prom_awake)}\u00a0строк" if is_ru else f"{len(prom_awake)} lines"

    # Pre-rendered Step 1 tabs and ALL panels (docker default, native & demo hidden)
    step1_order = ("docker", "native", "demo")
    step1_tabs_html = "\n".join(
        f'                <button type="button" class="mode-tab" role="tab" id="tab-run-{key}" '
        f'aria-selected="{"true" if key == "docker" else "false"}" '
        f'aria-controls="run-panel-{key}"'
        f'{" tabindex=\"-1\"" if key != "docker" else ""} '
        f'data-run-tab="{key}">{e(d["start"]["step1"]["tabs"][key]["label"])}</button>'
        for key in step1_order
    )
    step1_panels_parts = []
    for key in step1_order:
        t = d["start"]["step1"]["tabs"][key]
        bullets_html = "\n".join(f"                  <li>{e(b)}</li>" for b in t["bullets"])
        hidden_attr = "" if key == "docker" else " hidden"
        step1_panels_parts.append(
            f'            <div class="start-panel-grid" id="run-panel-{key}" role="tabpanel" aria-labelledby="tab-run-{key}" data-run-panel="{key}"{hidden_attr}>\n'
            '              <div class="start-panel-copy">\n'
            f'                <p class="card-summary">{e(t["summary"])}</p>\n'
            '                <ul class="bullet-list">\n'
            f"{bullets_html}\n"
            '                </ul>\n'
            '              </div>\n'
            '              <div class="terminal-card">\n'
            '                <div class="terminal-header">\n'
            f'                  <span class="terminal-title">{e(t["snippetLabel"])}</span>\n'
            f'                  {render_copy_btn(t["snippetKey"], d["hero"]["copyButton"])}\n'
            '                </div>\n'
            f'                <pre class="terminal-code" tabindex="0"><code>{e(snippets[t["snippetKey"]])}</code></pre>\n'
            f'                <p class="terminal-note">{e(t["note"])}</p>\n'
            '              </div>\n'
            '            </div>'
        )
    step1_panels_html = "\n".join(step1_panels_parts)

    # Pre-rendered Step 2 tabs and ALL panels (lan default, push hidden with security callout)
    step2_order = ("lan", "push")
    step2_tabs_html = "\n".join(
        f'                <button type="button" class="mode-tab" role="tab" id="tab-connect-{key}" '
        f'aria-selected="{"true" if key == "lan" else "false"}" '
        f'aria-controls="connect-panel-{key}"'
        f'{" tabindex=\"-1\"" if key != "lan" else ""} '
        f'data-connect-tab="{key}">{e(d["start"]["step2"]["tabs"][key]["label"])}</button>'
        for key in step2_order
    )
    step2_panels_parts = []
    for key in step2_order:
        t = d["start"]["step2"]["tabs"][key]
        bullets_html = "\n".join(f"                  <li>{e(b)}</li>" for b in t["bullets"])
        hidden_attr = "" if key == "lan" else " hidden"
        sec_callout = ""
        if key == "push":
            sec_callout = (
                '\n                <div class="security-callout">\n'
                '                  <svg class="icon-16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="square" aria-hidden="true">\n'
                '                    <rect x="3" y="7" width="10" height="7" rx="1"/>\n'
                '                    <path d="M5 7V5a3 3 0 0 1 6 0v2"/>\n'
                '                  </svg>\n'
                f'                  <p>{e(d["start"]["step2"]["muxzipSecurityNote"])}</p>\n'
                '                </div>'
            )
        step2_panels_parts.append(
            f'            <div class="start-panel-grid" id="connect-panel-{key}" role="tabpanel" aria-labelledby="tab-connect-{key}" data-connect-panel="{key}"{hidden_attr}>\n'
            '              <div class="start-panel-copy">\n'
            f'                <p class="card-summary">{e(t["summary"])}</p>\n'
            '                <ul class="bullet-list">\n'
            f"{bullets_html}\n"
            '                </ul>'
            f"{sec_callout}\n"
            '              </div>\n'
            '              <div class="terminal-card">\n'
            '                <div class="terminal-header">\n'
            f'                  <span class="terminal-title">{e(t["snippetLabel"])}</span>\n'
            f'                  {render_copy_btn(t["snippetKey"], d["hero"]["copyButton"])}\n'
            '                </div>\n'
            f'                <pre class="terminal-code" tabindex="0"><code>{e(snippets[t["snippetKey"]])}</code></pre>\n'
            f'                <p class="terminal-note">{e(t["note"])}</p>\n'
            '              </div>\n'
            '            </div>'
        )
    step2_panels_html = "\n".join(step2_panels_parts)

    # Pre-rendered ALL 4 Stack tabs and panels (Home Assistant default)
    stack_tabs_parts = []
    stack_panels_parts = []
    for idx, st in enumerate(d["stacks"]["tabs"]):
        sid = st["id"]
        is_first = idx == 0
        stack_tabs_parts.append(
            f'              <button type="button" class="stack-tab" role="tab" id="tab-{sid}" '
            f'aria-selected="{"true" if is_first else "false"}" '
            f'aria-controls="stack-panel-{sid}"'
            f'{" tabindex=\"-1\"" if not is_first else ""} '
            f'data-stack-tab="{sid}">\n'
            f'                <span class="tab-audience">{e(st["audience"])}</span>\n'
            f'                <span class="tab-label">{e(st["label"])}</span>\n'
            '              </button>'
        )
        smap = data["STACK_SNIPPET_MAP"][sid]
        primary_key = smap["primary"]
        secondary_key = smap.get("secondary")
        s_bullets_html = "\n".join(f"                    <li>{e(b)}</li>" for b in st["bullets"])
        hidden_attr = "" if is_first else " hidden"

        primary_card = (
            '                  <div class="terminal-card stack-terminal">\n'
            '                    <div class="terminal-header">\n'
            f'                      <span class="terminal-title">{e(st["snippetLabel"])}</span>\n'
            f'                      {render_copy_btn(primary_key, d["hero"]["copyButton"])}\n'
            '                    </div>\n'
            f'                    <pre class="terminal-code" tabindex="0"><code>{e(snippets[primary_key])}</code></pre>\n'
            '                  </div>'
        )
        if secondary_key:
            secondary_card = (
                '\n                  <div class="terminal-card stack-terminal">\n'
                '                    <div class="terminal-header">\n'
                f'                      <span class="terminal-title">{e(st["secondarySnippetLabel"])}</span>\n'
                f'                      {render_copy_btn(secondary_key, d["hero"]["copyButton"])}\n'
                '                    </div>\n'
                f'                    <pre class="terminal-code" tabindex="0"><code>{e(snippets[secondary_key])}</code></pre>\n'
                '                  </div>'
            )
            terminals_html = f'                <div class="dual-snippets">\n{primary_card}{secondary_card}\n                </div>'
        else:
            terminals_html = primary_card

        stack_panels_parts.append(
            f'            <div class="hw-card stack-panel" id="stack-panel-{sid}" role="tabpanel" aria-labelledby="tab-{sid}" data-stack-panel="{sid}"{hidden_attr}>\n'
            '              <div class="hw-bar">\n'
            '                <div class="hw-bar-left">\n'
            '                  <span class="hw-led led-cobalt" aria-hidden="true"></span>\n'
            f'                  <span class="hw-bar-eyebrow">{e(st["audience"])}</span>\n'
            '                </div>\n'
            f'                <span class="hw-bar-tag">{e(st["presetNote"])}</span>\n'
            '              </div>\n'
            '              <div class="hw-body stack-panel-grid">\n'
            '                <div class="stack-details">\n'
            f'                  <h3 class="card-title">{e(st["title"])}</h3>\n'
            f'                  <p class="card-summary">{e(st["summary"])}</p>\n'
            '                  <ul class="bullet-list">\n'
            f"{s_bullets_html}\n"
            '                  </ul>\n'
            '                </div>\n'
            f"{terminals_html}\n"
            '              </div>\n'
            '            </div>'
        )
    stack_tabs_html = "\n".join(stack_tabs_parts)
    stack_panels_html = "\n".join(stack_panels_parts)

    # Pre-rendered 8-row comparison table
    compare_rows_html = "\n".join(
        f"              <tr>"
        f'<th scope="row">{e(r["label"])}</th>'
        f'<td class="col-observer">{e(r["observer"])}</td>'
        f"<td>{e(r['retroshelf'])}</td>"
        f"<td>{e(r['builtin'])}</td>"
        f"</tr>"
        for r in d["comparison"]["rows"]
    )

    # Pre-rendered 8 FAQs (first item open by default)
    faq_html = "\n".join(
        f'            <details class="faq-item"{" open" if idx == 0 else ""}>'
        f'<summary><span>{e(it["q"])}</span><span class="faq-toggle-icon" aria-hidden="true"></span></summary>'
        f'<p class="faq-answer">{e(it["a"])}</p>'
        f"</details>"
        for idx, it in enumerate(d["hardwareAndFaq"]["faqItems"])
    )

    # Engineering cards
    eng_cards_html = "\n".join(
        f'              <article class="panel-card eng-card">\n'
        f'                <span class="mono-pill">{e(c["tag"])}</span>\n'
        f'                <h3>{e(c["title"])}</h3>\n'
        f'                <p>{e(c["body"])}</p>\n'
        f"              </article>"
        for c in d["engineering"]["cards"]
    )

    w = d["sleepPlayground"]["widget"]
    axis_html = "\n".join(f"                <span>{e(lbl)}</span>" for lbl in w["sparklineAxes"])
    json_ld = build_json_ld(data, lang)

    return f"""<!DOCTYPE html>
<html lang="{lang}" data-theme="light" data-asset-base="{prefix}">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta http-equiv="Content-Security-Policy" content="{CSP_POLICY}">
  <meta name="referrer" content="strict-origin-when-cross-origin">
  <meta name="robots" content="index, follow, max-image-preview:large">
  <title>{e(meta_title)}</title>
  <meta name="description" content="{e(meta_desc)}">
  <meta name="color-scheme" content="light dark">
  <meta name="theme-color" content="#f4ede0" id="meta-theme-color">

  <link rel="canonical" href="{page_url}">
  <link rel="alternate" hreflang="en" href="{BASE_URL}">
  <link rel="alternate" hreflang="ru" href="{RU_URL}">
  <link rel="alternate" hreflang="x-default" href="{BASE_URL}">
  <link rel="alternate" type="text/markdown" href="{md_url}">
{rel_me_tags}

  <meta property="og:type" content="website">
  <meta property="og:site_name" content="muos-observer">
  <meta property="og:locale" content="{og_locale}">
  <meta property="og:locale:alternate" content="{og_locale_alt}">
  <meta property="og:url" content="{page_url}">
  <meta property="og:title" content="{e(meta_title)}">
  <meta property="og:description" content="{e(meta_desc)}">
  <meta property="og:image" content="{og_img}">
  <meta property="og:image:type" content="image/png">
  <meta property="og:image:width" content="1200">
  <meta property="og:image:height" content="630">
  <meta property="og:image:alt" content="{e(plain_md(seo['ogAlt']))}">
  <meta name="twitter:card" content="summary_large_image">
  <meta name="twitter:title" content="{e(meta_title)}">
  <meta name="twitter:description" content="{e(meta_desc)}">
  <meta name="twitter:image" content="{og_img}">
  <meta name="twitter:image:alt" content="{e(plain_md(seo['ogAlt']))}">

  <link rel="icon" href="{prefix}favicon.ico" sizes="32x32">
  <link rel="icon" type="image/png" sizes="48x48" href="{prefix}favicon-48x48.png">
  <link rel="icon" type="image/svg+xml" href="{prefix}favicon.svg" sizes="any">
  <link rel="apple-touch-icon" sizes="180x180" href="{prefix}apple-touch-icon.png">
  <link rel="manifest" href="{prefix}site.webmanifest">
  <link rel="preload" as="image" href="{prefix}assets/wrapped-preview-rg40xxh.webp" fetchpriority="high">

  <script type="application/ld+json">
{json_ld}
  </script>

  <script src="{prefix}theme-init.js"></script>
  <link rel="stylesheet" href="{prefix}styles.css">
</head>
<body>
  <a class="skip-link" href="#main-content">{e(a11y["skipLink"])}</a>
  <span id="sr-status" class="sr-only" role="status" aria-live="polite"></span>

  <!-- 1. Top Release Metadata Strip -->
  <div class="ecosystem-strip">
    <div class="container ecosystem-inner">
      <div class="ecosystem-left">
        <span class="eco-kicker">{e(d["ecosystemStrip"]["label"])}</span>
      </div>
      <div class="ecosystem-badges" role="group" aria-label="{e(a11y['projectMeta'])}">
        <a class="mono-pill" href="{e(eco['releaseUrl'])}" target="_blank" rel="noopener">{e(d["ecosystemStrip"]["releaseBadge"])}</a>
        <span class="mono-pill">{e(d["ecosystemStrip"]["licenseBadge"])}</span>
        <span class="mono-pill pill-jade">{e(d["ecosystemStrip"]["privacyBadge"])}</span>
      </div>
    </div>
  </div>

  <!-- 2. Sticky Header -->
  <header class="site-header">
    <div class="container header-inner">
      <a class="brand" href="#top" aria-label="{e(a11y['homeLink'])}">
        <span class="brand-mark" aria-hidden="true">
          <svg width="28" height="28" viewBox="0 0 28 28" fill="none">
            <rect x="1" y="3" width="26" height="22" rx="3" fill="var(--hdr-bg)" stroke="var(--border)" stroke-width="2"/>
            <rect x="4" y="6" width="20" height="11" rx="1" fill="var(--panel)"/>
            <rect x="6" y="8" width="6" height="7" fill="var(--accent)"/>
            <rect x="14" y="10" width="8" height="2" fill="var(--accent-2)"/>
            <rect x="14" y="13" width="5" height="2" fill="var(--jade)"/>
            <rect x="5" y="19" width="5" height="3" fill="var(--hdr-ink)"/>
            <rect x="18" y="19" width="2" height="3" fill="var(--accent)"/>
            <rect x="21" y="19" width="2" height="3" fill="var(--gold)"/>
          </svg>
        </span>
        <span class="brand-name">muos-observer</span>
      </a>

      <nav class="main-nav" aria-label="{e(a11y['primaryNav'])}">
        <a href="#wrapped-demo">{e(d["nav"]["links"]["wrapped"])}</a>
        <a href="#sleep-telemetry">{e(d["nav"]["links"]["sleep"])}</a>
        <a href="#start">{e(d["nav"]["links"]["start"])}</a>
        <a href="#stacks">{e(d["nav"]["links"]["stacks"])}</a>
        <a href="#compare">{e(d["nav"]["links"]["compare"])}</a>
      </nav>

      <div class="header-controls">
        <nav class="segmented" aria-label="{e(a11y['languageNav'])}">
          {lang_nav}
        </nav>

        <div class="segmented theme-switch" role="group" aria-label="{e(a11y['themeGroup'])}">
          <button type="button" class="seg-btn" data-theme-btn="system" aria-pressed="true" title="{e(d['nav']['themeOptions']['system'])}">
            <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="square" aria-hidden="true">
              <rect x="2" y="3" width="12" height="8" rx="1"/>
              <path d="M5 13h6M8 11v2"/>
            </svg>
            <span class="seg-label">{e(d["nav"]["themeOptions"]["system"])}</span>
          </button>
          <button type="button" class="seg-btn" data-theme-btn="light" aria-pressed="false" title="{e(d['nav']['themeOptions']['light'])}">
            <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="square" aria-hidden="true">
              <circle cx="8" cy="8" r="3"/>
              <path d="M8 1.5v2M8 12.5v2M1.5 8h2M12.5 8h2M3.4 3.4l1.4 1.4M11.2 11.2l1.4 1.4M12.6 3.4l-1.4 1.4M4.8 11.2l-1.4 1.4"/>
            </svg>
            <span class="seg-label">{e(d["nav"]["themeOptions"]["light"])}</span>
          </button>
          <button type="button" class="seg-btn" data-theme-btn="dark" aria-pressed="false" title="{e(d['nav']['themeOptions']['dark'])}">
            <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="square" aria-hidden="true">
              <path d="M12.8 10.2A5.5 5.5 0 0 1 5.8 3.2a5.5 5.5 0 1 0 7 7Z"/>
            </svg>
            <span class="seg-label">{e(d["nav"]["themeOptions"]["dark"])}</span>
          </button>
        </div>

        <a class="btn btn-icon" href="{e(eco['repoUrl'])}" target="_blank" rel="noopener" aria-label="GitHub">
          <svg class="icon-16" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true">
            <path d="M8 0.5a7.5 7.5 0 0 0-2.37 14.62c.38.07.52-.16.52-.36v-1.27c-2.1.46-2.54-1.01-2.54-1.01-.34-.87-.84-1.1-.84-1.1-.69-.47.05-.46.05-.46.76.05 1.16.78 1.16.78.68 1.16 1.78.83 2.21.63.07-.49.27-.83.49-1.02-1.68-.19-3.44-.84-3.44-3.73 0-.82.3-1.5.78-2.03-.08-.19-.34-.96.07-2 0 0 .64-.2 2.09.78a7.2 7.2 0 0 1 3.8 0c1.45-.98 2.09-.78 2.09-.78.41 1.04.15 1.81.07 2 .49.53.78 1.21.78 2.03 0 2.9-1.76 3.54-3.45 3.73.28.24.52.71.52 1.43v2.12c0 .2.14.44.52.36A7.5 7.5 0 0 0 8 0.5Z"/>
          </svg>
          <span class="gh-label">{e(d["nav"]["githubLabel"])}</span>
        </a>
      </div>
    </div>
  </header>

  <main id="main-content">
    <!-- 3. Focused Hero + Interactive Summary Card -->
    <section id="top" class="section hero-section">
      <div class="container hero-grid">
        <div class="hero-copy">
          <p class="kicker-pill">{e(d["hero"]["kicker"])}</p>
          <h1 class="hero-title">{e(d["hero"]["headline"])}</h1>
          <p class="hero-lead">{e(d["hero"]["subhead"])}</p>

          <ul class="fact-chips" aria-label="{e(a11y['heroFacts'])}">
{hero_facts_html}
          </ul>

          <div class="cta-row">
            <a href="#start" class="btn btn-primary">{e(d["hero"]["ctaPrimary"])}</a>
            <a class="btn btn-secondary" href="{e(eco['repoUrl'])}" target="_blank" rel="noopener">
              <span>{e(d["hero"]["ctaRepo"])}</span>
              <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square" aria-hidden="true">
                <path d="M5 11L11 5M6 5h5v5"/>
              </svg>
            </a>
          </div>

          <p class="hero-hint">
            <span>{e(d["hero"]["demoHintPrefix"])}</span>
            <a href="#start" id="hero-demo-link">{e(d["hero"]["demoHintLink"])}</a>
          </p>
        </div>

        <!-- Streamlined Interactive Summary Card -->
        <aside id="wrapped-demo" class="hw-card wrapped-card" aria-labelledby="wrapped-heading">
          <div class="hw-bar">
            <div class="hw-bar-left">
              <span class="hw-led led-jade" aria-hidden="true"></span>
              <span class="hw-bar-eyebrow" id="wrapped-heading">{e(d["wrappedPlayground"]["eyebrow"])}</span>
            </div>
            <span class="hw-bar-tag">1080x1350 SVG/PNG</span>
          </div>

          <div class="hw-body">
            <div class="wrapped-stage" id="wrapped-svg-stage">
              <img src="{prefix}assets/wrapped-preview-rg40xxh.webp" width="540" height="675" alt="{e(plain_md(seo['wrappedAlt']))}" fetchpriority="high" decoding="async">
            </div>

            <p class="wrapped-summary-line" id="wrapped-summary-line" aria-live="polite">{e(init_card_summary)}</p>

            <div class="playground-controls">
              <div class="control-group">
                <span class="control-label" id="wrapped-style-label">{e(d["wrappedPlayground"]["styleLabel"])}</span>
                <div class="segmented seg-wrap" role="group" aria-labelledby="wrapped-style-label">
                  <button type="button" class="seg-btn" data-wrapped-theme="midnight" aria-pressed="true">{e(d["wrappedPlayground"]["styles"]["midnight"])}</button>
                  <button type="button" class="seg-btn" data-wrapped-theme="daylight" aria-pressed="false">{e(d["wrappedPlayground"]["styles"]["daylight"])}</button>
                  <button type="button" class="seg-btn" data-wrapped-theme="default" aria-pressed="false">{e(d["wrappedPlayground"]["styles"]["default"])}</button>
                </div>
              </div>

              <div class="control-group">
                <span class="control-label" id="wrapped-period-label">{e(d["wrappedPlayground"]["periodLabel"])}</span>
                <div class="segmented seg-wrap" role="group" aria-labelledby="wrapped-period-label">
                  <button type="button" class="seg-btn" data-wrapped-period="all" aria-pressed="true">{e(d["wrappedPlayground"]["periods"]["all"])}</button>
                  <button type="button" class="seg-btn" data-wrapped-period="year" aria-pressed="false">{e(d["wrappedPlayground"]["periods"]["year"])}</button>
                  <button type="button" class="seg-btn" data-wrapped-period="30d" aria-pressed="false">{e(d["wrappedPlayground"]["periods"]["30d"])}</button>
                </div>
              </div>

              <div class="control-group">
                <span class="control-label" id="wrapped-device-label">{e(d["wrappedPlayground"]["deviceLabel"])}</span>
                <div class="segmented seg-wrap" role="group" aria-labelledby="wrapped-device-label">
                  <button type="button" class="seg-btn" data-wrapped-device="rg40xxh" aria-pressed="true">{e(d["wrappedPlayground"]["devices"]["rg40xxh"])}</button>
                  <button type="button" class="seg-btn" data-wrapped-device="rg35xxsp" aria-pressed="false">{e(d["wrappedPlayground"]["devices"]["rg35xxsp"])}</button>
                  <button type="button" class="seg-btn" data-wrapped-device="all" aria-pressed="false">{e(d["wrappedPlayground"]["devices"]["all"])}</button>
                </div>
              </div>
            </div>

            <div class="wrapped-actions">
              <button type="button" class="btn btn-secondary btn-sm" id="btn-zoom-card" aria-label="{e(a11y['zoomOpen'])}">
                <span>{e(d["wrappedPlayground"]["zoomButton"])}</span>
              </button>
              <button type="button" class="btn btn-primary btn-sm" id="btn-download-png">
                <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square" aria-hidden="true">
                  <path d="M8 2v8M4.5 7.5L8 11l3.5-3.5M2 13.5h12"/>
                </svg>
                <span>{e(d["wrappedPlayground"]["downloadPng"])}</span>
              </button>
              <button type="button" class="btn btn-secondary btn-sm" id="btn-download-svg">
                <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square" aria-hidden="true">
                  <path d="M8 2v8M4.5 7.5L8 11l3.5-3.5M2 13.5h12"/>
                </svg>
                <span>{e(d["wrappedPlayground"]["downloadSvg"])}</span>
              </button>
            </div>

            <p class="caption-note" id="wrapped-period-note" hidden>{e(d["wrappedPlayground"]["periodHistoryNote"])}</p>
            <p class="caption-note muted">{e(d["wrappedPlayground"]["syntheticNote"])}</p>
          </div>
        </aside>
      </div>
    </section>

    <dialog id="wrapped-dialog" class="card-dialog" aria-labelledby="wrapped-dialog-title">
      <div class="card-dialog-head">
        <p class="card-dialog-title" id="wrapped-dialog-title">{e(a11y["cardDialogTitle"])}</p>
        <button type="button" class="btn btn-secondary btn-sm" id="btn-close-wrapped-dialog">{e(a11y["zoomClose"])}</button>
      </div>
      <div class="card-dialog-body" id="wrapped-dialog-stage"></div>
    </dialog>

    <!-- 4. Three Core Capabilities -->
    <section id="highlights" class="section highlights-section band-alt">
      <div class="container">
        <div class="highlights-grid">
          <article class="panel-card highlight-card">
            <span class="mono-pill pill-jade">{e(d["highlights"][0]["tag"])}</span>
            <h2>{e(d["highlights"][0]["title"])}</h2>
            <p>{e(d["highlights"][0]["body"])}</p>
          </article>
          <article class="panel-card highlight-card">
            <span class="mono-pill pill-cobalt">{e(d["highlights"][1]["tag"])}</span>
            <h2>{e(d["highlights"][1]["title"])}</h2>
            <p>{e(d["highlights"][1]["body"])}</p>
          </article>
          <article class="panel-card highlight-card">
            <span class="mono-pill pill-accent">{e(d["highlights"][2]["tag"])}</span>
            <h2>{e(d["highlights"][2]["title"])}</h2>
            <p>{e(d["highlights"][2]["body"])}</p>
          </article>
        </div>
      </div>
    </section>

    <!-- 5. Interactive Battery Lab Section -->
    <section id="sleep-telemetry" class="section">
      <div class="container sleep-grid">
        <div class="sleep-copy">
          <p class="eyebrow">{e(d["sleepPlayground"]["eyebrow"])}</p>
          <h2 class="section-title">{e(d["sleepPlayground"]["title"])}</h2>
          <p class="section-subhead">{e(d["sleepPlayground"]["subhead"])}</p>

          <div class="accent-stack">
            <article class="accent-card accent-jade">
              <h3>{e(d["sleepPlayground"]["points"][0]["title"])}</h3>
              <p>{e(d["sleepPlayground"]["points"][0]["body"])}</p>
            </article>
            <article class="accent-card accent-gold">
              <h3>{e(d["sleepPlayground"]["points"][1]["title"])}</h3>
              <p>{e(d["sleepPlayground"]["points"][1]["body"])}</p>
            </article>
            <article class="accent-card accent-cobalt">
              <h3>{e(d["sleepPlayground"]["points"][2]["title"])}</h3>
              <p>{e(d["sleepPlayground"]["points"][2]["body"])}</p>
            </article>
          </div>
        </div>

        <div class="hw-card sleep-widget" id="sleep-widget" data-state="awake">
          <div class="hw-bar">
            <div class="hw-bar-left">
              <span class="hw-led" id="sleep-led" aria-hidden="true"></span>
              <span class="hw-bar-eyebrow">{e(w["title"])}</span>
            </div>
            <span class="status-pill" id="sleep-status-pill">{e(w["statusLabels"]["awake"])}</span>
          </div>

          <div class="hw-body">
            <div class="sleep-toolbar">
              <p class="device-meta">{e(w["deviceMeta"])}</p>
              <div class="segmented seg-wrap" role="group" aria-label="{e(a11y['sleepStateGroup'])}">
                <button type="button" class="seg-btn" data-sleep-state="awake" aria-pressed="true">{e(w["states"]["awake"])}</button>
                <button type="button" class="seg-btn" data-sleep-state="offline" aria-pressed="false">{e(w["states"]["offline"])}</button>
                <button type="button" class="seg-btn" data-sleep-state="woke" aria-pressed="false">{e(w["states"]["woke"])}</button>
              </div>
            </div>

            <dl class="kv-grid" aria-live="polite">
              <div class="kv-item">
                <dt>{e(w["fields"]["battery"])}</dt>
                <dd data-sleep-field="battery">{e(w["stateValues"]["awake"]["battery"])}</dd>
              </div>
              <div class="kv-item">
                <dt>{e(w["fields"]["socTemp"])}</dt>
                <dd data-sleep-field="socTemp">{e(w["stateValues"]["awake"]["socTemp"])}</dd>
              </div>
              <div class="kv-item">
                <dt>{e(w["fields"]["wifi"])}</dt>
                <dd data-sleep-field="wifi">{e(w["stateValues"]["awake"]["wifi"])}</dd>
              </div>
              <div class="kv-item">
                <dt>{e(w["fields"]["sleepDrain"])}</dt>
                <dd data-sleep-field="sleepDrain">{e(w["stateValues"]["awake"]["sleepDrain"])}</dd>
              </div>
              <div class="kv-item kv-wide">
                <dt>{e(w["fields"]["nowPlaying"])}</dt>
                <dd data-sleep-field="nowPlaying">{e(w["stateValues"]["awake"]["nowPlaying"])}</dd>
              </div>
            </dl>

            <div class="subpanel">
              <div class="subpanel-head">
                <span class="subpanel-title">{e(w["sparklineTitle"])}</span>
                <span class="mono-tag" id="sparkline-badge">{e(w["sparklineBadges"]["awake"])}</span>
              </div>
              <div id="sparkline-container" class="sparkline-wrap"></div>
              <div class="sparkline-axis" aria-hidden="true">
{axis_html}
              </div>
              <p class="caption-note" id="sparkline-caption">{e(w["sparklineCaptions"]["awake"])}</p>
            </div>

            <details class="inline-details">
              <summary>
                <span>{e(w["metricsSummary"])}</span>
                <span class="mono-tag" id="metrics-count-tag">{e(metrics_awake_count)}</span>
              </summary>
              <div class="inline-details-body">
                <pre class="metrics-code" tabindex="0"><code id="metrics-output">{prom_html}</code></pre>
                <p class="caption-note" id="metrics-annotation">{e(w["metricsAnnotations"]["awake"])}</p>
              </div>
            </details>
          </div>
        </div>
      </div>
    </section>

    <!-- 6. Setup Flow (All panels pre-rendered) -->
    <section id="start" class="section band-alt">
      <div class="container">
        <div class="section-head">
          <p class="eyebrow">{e(d["start"]["eyebrow"])}</p>
          <h2 class="section-title">{e(d["start"]["title"])}</h2>
          <p class="section-subhead">{e(d["start"]["subhead"])}</p>
        </div>

        <div class="start-steps">
          <div class="panel-card">
            <div class="start-card-head">
              <div class="start-card-title-wrap">
                <span class="step-num">01</span>
                <h3 class="card-title">{e(d["start"]["step1"]["title"])}</h3>
              </div>
              <div class="mode-tabs" role="tablist" aria-label="{e(a11y['step1Tabs'])}">
{step1_tabs_html}
              </div>
            </div>
{step1_panels_html}
          </div>

          <div class="panel-card" id="muxzip-install">
            <div class="start-card-head">
              <div class="start-card-title-wrap">
                <span class="step-num">02</span>
                <h3 class="card-title">{e(d["start"]["step2"]["title"])}</h3>
              </div>
              <div class="mode-tabs" role="tablist" aria-label="{e(a11y['step2Tabs'])}">
{step2_tabs_html}
              </div>
            </div>
{step2_panels_html}
          </div>
        </div>

        <details class="advanced-drawer" id="stacks" open>
          <summary>
            <span class="drawer-summary-copy">
              <span class="drawer-title">{e(d["stacks"]["drawerTitle"])}</span>
              <span class="drawer-sub">{e(d["stacks"]["drawerSub"])}</span>
            </span>
            <span class="faq-toggle-icon" aria-hidden="true"></span>
          </summary>
          <div class="drawer-body">
            <div class="stack-tabs" role="tablist" aria-label="{e(a11y['stackTabs'])}">
{stack_tabs_html}
            </div>
{stack_panels_html}
          </div>
        </details>
      </div>
    </section>

    <!-- 7. Comparison Table -->
    <section id="compare" class="section">
      <div class="container">
        <div class="section-head">
          <p class="eyebrow">{e(d["comparison"]["eyebrow"])}</p>
          <h2 class="section-title">{e(d["comparison"]["title"])}</h2>
          <p class="section-subhead">{e(d["comparison"]["subhead"])}</p>
        </div>

        <p class="table-scroll-hint">{e(d["comparison"]["scrollHint"])}</p>
        <div class="table-frame" role="region" aria-label="{e(a11y['compareRegion'])}" tabindex="0">
          <table class="compare-table">
            <thead>
              <tr>
                <th scope="col" class="col-criterion">{e(d["comparison"]["columns"]["criterion"])}</th>
                <th scope="col" class="col-observer">
                  <span class="th-name">{e(d["comparison"]["columns"]["observer"]["name"])}</span>
                  <span class="mono-pill pill-jade">{e(d["comparison"]["columns"]["observer"]["badge"])}</span>
                </th>
                <th scope="col">
                  <span class="th-name">{e(d["comparison"]["columns"]["retroshelf"]["name"])}</span>
                  <span class="mono-pill">{e(d["comparison"]["columns"]["retroshelf"]["badge"])}</span>
                </th>
                <th scope="col">
                  <span class="th-name">{e(d["comparison"]["columns"]["builtin"]["name"])}</span>
                  <span class="mono-pill">{e(d["comparison"]["columns"]["builtin"]["badge"])}</span>
                </th>
              </tr>
            </thead>
            <tbody id="compare-tbody">
{compare_rows_html}
            </tbody>
          </table>
        </div>
      </div>
    </section>

    <!-- 8. Tested Hardware, Non-goals, FAQ & Under the Hood -->
    <section id="faq" class="section band-alt">
      <div class="container">
        <div class="faq-grid">
          <div class="panel-card hardware-card">
            <span class="mono-pill pill-jade">Andromeda 2606 · Supernova 2612</span>
            <h2 class="card-title">{e(d["hardwareAndFaq"]["hardwareTitle"])}</h2>
            <p class="card-summary">{e(d["hardwareAndFaq"]["hardwareVerified"])}</p>
            <p class="card-summary">{e(d["hardwareAndFaq"]["hardwareSupported"])}</p>

            <div class="non-goals-box">
              <h3>{e(d["hardwareAndFaq"]["nonGoalsTitle"])}</h3>
              <p>{e(d["hardwareAndFaq"]["nonGoalsBody"])}</p>
            </div>

            <div class="terminal-card probe-terminal">
              <div class="terminal-header">
                <span class="terminal-title">{e(d["hardwareAndFaq"]["probeTitle"])}</span>
                {render_copy_btn("probeDump", d["hero"]["copyButton"])}
              </div>
              <pre class="terminal-code" tabindex="0"><code>{e(snippets["probeDump"])}</code></pre>
              <p class="terminal-note">{e(d["hardwareAndFaq"]["probeNote"])}</p>
            </div>
          </div>

          <div class="faq-col">
            <h2 class="section-title faq-heading">{e(d["hardwareAndFaq"]["faqTitle"])}</h2>
            <div class="faq-list" id="faq-list">
{faq_html}
            </div>
          </div>
        </div>

        <details class="advanced-drawer" id="engineering">
          <summary>
            <span class="drawer-summary-copy">
              <span class="drawer-title">{e(d["engineering"]["drawerTitle"])}</span>
              <span class="drawer-sub">{e(d["engineering"]["drawerSub"])}</span>
            </span>
            <span class="faq-toggle-icon" aria-hidden="true"></span>
          </summary>
          <div class="drawer-body">
            <div class="eng-grid">
{eng_cards_html}
            </div>
          </div>
        </details>
      </div>
    </section>
  </main>

  <!-- 9. Footer -->
  <footer class="site-footer">
    <div class="container">
      <div class="hw-card companion-card">
        <div class="hw-body companion-inner">
          <div class="companion-copy">
            <span class="mono-pill pill-cobalt">{e(d["footer"]["ecosystemCard"]["kicker"])}</span>
            <h2 class="companion-title">{e(d["footer"]["ecosystemCard"]["title"])}</h2>
            <p class="companion-body">{e(d["footer"]["ecosystemCard"]["body"])}</p>
          </div>
          <div class="companion-cta">
            <a class="btn btn-primary" href="{e(eco['neoretroUrl'])}" target="_blank" rel="noopener">
              <span>{e(d["footer"]["ecosystemCard"]["cta"])}</span>
              <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square" aria-hidden="true">
                <path d="M5 11L11 5M6 5h5v5"/>
              </svg>
            </a>
          </div>
        </div>
      </div>

      <div class="footer-grid">
        <div class="footer-about">
          <h2 class="footer-brand">{e(d["footer"]["repoTitle"])}</h2>
          <p class="footer-desc">{e(d["footer"]["repoBody"])}</p>
          <p class="footer-author">{e(d["footer"]["authorPrefix"])} <a href="https://websanya.ru/" target="_blank" rel="noopener">{e(d["footer"]["authorName"])}</a></p>
        </div>

        <nav class="footer-links" aria-label="{e(a11y['docsNav'])}">
          <a href="{e(eco['repoUrl'])}" target="_blank" rel="noopener">{e(d["footer"]["links"]["github"])}</a>
          <a href="{e(eco['releaseUrl'])}" target="_blank" rel="noopener">{e(d["footer"]["links"]["release"])}</a>
          <a href="{e(eco['changelogUrl'])}" target="_blank" rel="noopener">{e(d["footer"]["links"]["changelog"])}</a>
          <a href="{e(eco['docsArchUrl'])}" target="_blank" rel="noopener">{e(d["footer"]["links"]["architecture"])}</a>
          <a href="{e(eco['docsPushUrl'])}" target="_blank" rel="noopener">{e(d["footer"]["links"]["httpsPush"])}</a>
          <a href="{e(eco['docsDashboardsUrl'])}" target="_blank" rel="noopener">{e(d["footer"]["links"]["dashboards"])}</a>
          <a href="{e(eco['licenseUrl'])}" target="_blank" rel="noopener">{e(d["footer"]["links"]["license"])}</a>
        </nav>
      </div>

      <div class="footer-bottom">
        <p>{e(d["footer"]["bottomNote"])}</p>
      </div>
    </div>
  </footer>

  <script src="{prefix}app.js" defer></script>
</body>
</html>
"""


def build_sitemap(release_date: str) -> str:
    return f"""<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"
        xmlns:xhtml="http://www.w3.org/1999/xhtml">
  <url>
    <loc>{BASE_URL}</loc>
    <lastmod>{release_date}</lastmod>
    <xhtml:link rel="alternate" hreflang="en" href="{BASE_URL}" />
    <xhtml:link rel="alternate" hreflang="ru" href="{RU_URL}" />
    <xhtml:link rel="alternate" hreflang="x-default" href="{BASE_URL}" />
  </url>
  <url>
    <loc>{RU_URL}</loc>
    <lastmod>{release_date}</lastmod>
    <xhtml:link rel="alternate" hreflang="en" href="{BASE_URL}" />
    <xhtml:link rel="alternate" hreflang="ru" href="{RU_URL}" />
    <xhtml:link rel="alternate" hreflang="x-default" href="{BASE_URL}" />
  </url>
</urlset>
"""


def build_404_html() -> str:
    return f"""<!DOCTYPE html>
<html lang="en" data-theme="light">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta http-equiv="Content-Security-Policy" content="{CSP_POLICY_404}">
  <meta name="referrer" content="strict-origin-when-cross-origin">
  <meta name="robots" content="noindex">
  <title>404 | muos-observer</title>
  <meta name="color-scheme" content="light dark">
  <meta name="theme-color" content="#f4ede0" id="meta-theme-color">

  <link rel="icon" href="/muos-observer/favicon.ico" sizes="32x32">
  <link rel="icon" type="image/png" sizes="48x48" href="/muos-observer/favicon-48x48.png">
  <link rel="icon" type="image/svg+xml" href="/muos-observer/favicon.svg" sizes="any">
  <link rel="apple-touch-icon" sizes="180x180" href="/muos-observer/apple-touch-icon.png">

  <script src="/muos-observer/theme-init.js"></script>
  <link rel="stylesheet" href="/muos-observer/styles.css">
</head>
<body>
  <header class="site-header">
    <div class="container header-inner">
      <a class="brand" href="/muos-observer/">
        <span class="brand-name">muos-observer</span>
      </a>
    </div>
  </header>

  <main id="main-content" class="section">
    <div class="container">
      <span class="mono-pill">HTTP 404</span>
      <h1 class="section-title">Page not found</h1>
      <p class="section-subhead">The requested URL does not exist under /muos-observer/.</p>
      <p class="section-subhead" lang="ru">Запрошенная страница не найдена в разделе /muos-observer/.</p>
      <div class="cta-row">
        <a class="btn btn-primary" href="/muos-observer/">muos-observer (EN)</a>
        <a class="btn btn-secondary" href="/muos-observer/ru/" hreflang="ru" lang="ru">muos-observer (RU)</a>
        <a class="btn btn-secondary" href="/">websanya Open Source</a>
        <a class="btn btn-secondary" href="https://github.com/websanya/muos-observer">GitHub repository</a>
      </div>
    </div>
  </main>
</body>
</html>
"""


def build_llms_txt(data: dict) -> str:
    rel = data["RELEASE"]
    eco = data["ECOSYSTEM_LINKS"]
    ver = rel["tag"]
    rdate = rel["date"]
    return f"""# muos-observer

> `muos-observer` is a self-hosted Go service by Alexander Goncharov (`websanya`) with embedded SQLite that tracks playtime and overnight battery drain on muOS (MustardOS) Andromeda 2606 and Supernova 2612 handhelds, adding Battery Lab sleep classification, 1080x1350 summary cards, optional RetroAchievements sync, native MQTT Home Assistant auto-discovery, and Prometheus, Grafana, Zabbix, and Loki exports.

### Disambiguation
- `muos-observer` is a personal homelab and retro-gaming telemetry service for MustardOS (`muOS`) handhelds such as Anbernic RG40XX H. It is not affiliated with U.S. Navy MUOS (Mobile User Objective System) satellites or satellite tracking networks.

### Verified facts
- Current release: `{ver}` (released `{rdate}`, MIT License).
- Runtime and platforms: static Go binary (~7 MB `.tar.gz` archive, ~12 MB unpacked) for `linux/amd64`, `linux/arm64`, and `darwin/arm64`, or a multi-arch Docker image (`{rel["image"]}`) with embedded pure-Go SQLite (`CGO_ENABLED=0`, no cloud accounts).
- Startup flow and Supernova 2612 warning: target muOS Andromeda 2606 or Supernova 2612. Run `init`, then `doctor`, then `run`. For HTTPS push on 2612, enable Web Dashboard plus Configuration -> General Settings -> Advanced -> User Hook Scripts, and always pass `pack-muxzip -target supernova` because the default 2606 `init/` layout can overwrite unrelated startup files on 2612. (LAN pull needs only Web Dashboard.)
- Verified hardware: Anbernic RG40XX H with one or two SD cards on Andromeda and two cards on Supernova. Battery Lab uses a matching kernel S3 record to measure sleep on Supernova.
- Handheld impact and token safety: LAN polling installs nothing on the handheld and does not write to the SD card. Optional travel HTTPS push installs one script via Archive Manager, buffers payloads in `/tmp` tmpfs, and embeds a per-device Bearer token in `.muxzip` (FAT/exFAT SD cards do not enforce Unix `0600` permissions; delete `.muxzip` from `ARCHIVE/` right after installing).
- Battery Lab: classifies offline windows after wake into `confirmed_sleep`, `probable_sleep`, `offline_unknown`, `reboot`, `charging_interrupted`, or `insufficient_data` with quantization uncertainty bounds, exposed via `/api/v1/battery-lab`, `/api/v1/status`, and the Web UI.
- Home Assistant and observability: built-in Web UI (`/`), summary cards (`/wrapped`, `/api/v1/wrapped`), native MQTT 3.1.1 Home Assistant auto-discovery (`sinks.mqtt` with LWT, `expire_after`, and `publish_game_title: false` default), Prometheus `/metrics`, Grafana Infinity presets, Zabbix templates, direct Loki push, split ingest listener (`sinks.http.ingest.listen`), and `init`, `doctor`, `healthcheck`, and allowlist-sanitized `probe -dump-sanitized` CLI commands.

### Non-goals
- Not a hosted cloud service, does not sync saves or ROMs, and does not include built-in user authentication on the web UI (keep port 9477 on loopback or private LAN and isolate external push on `sinks.http.ingest.listen`).

### Citation
- Cite as `muos-observer ({ver}) by Alexander Goncharov (websanya)`, linking `{BASE_URL}` and `{eco["repoUrl"]}`.

## Pages and Markdown mirrors
- [Landing page (EN)]({BASE_URL}): Interactive English overview, Battery Lab simulator, summary card generator, and setup guide
- [Markdown mirror (EN)]({BASE_URL}index.md): Plain Markdown copy of the English landing page
- [Landing page (RU)]({RU_URL}): Interactive Russian overview, Battery Lab simulator, summary card generator, and setup guide
- [Markdown mirror (RU)]({RU_URL}index.md): Plain Markdown copy of the Russian landing page

## Repository and documentation
- [GitHub repository]({eco["repoUrl"]}): Source code, issue tracker, and Discussions
- [Release {ver}]({eco["releaseUrl"]}): Multi-arch static binaries, checksums, CycloneDX SBOM, and SLSA provenance
- [Changelog]({eco["changelogUrl"]}): Full release history including Battery Lab and Home Assistant MQTT
- [Minimal quickstart config]({eco["quickstartUrl"]}): Ready-to-edit minimal LAN pull YAML configuration
- [Architecture guide]({eco["docsArchUrl"]}): Data flow, Battery Lab sleep state machine, and muOS Andromeda schema notes
- [HTTPS push guide]({eco["docsPushUrl"]}): Reverse proxy setup, split ingest listener, and `.muxzip` packaging
- [Dashboards guide]({eco["docsDashboardsUrl"]}): Prometheus Grafana dashboard, Zabbix 7/8 template, and Loki setup

## Related projects and author
- [NeoRetro for muOS]({NEORETRO_URL}): Companion Dark and Light muOS Andromeda themes sharing the same palettes
- [NeoRetro llms.txt]({NEORETRO_URL}llms.txt): Project facts for NeoRetro for muOS
- [websanya Open Source Hub]({ORIGIN}): Root GitHub Pages catalog of Alexander Goncharov's OSS projects
- [Alexander Goncharov (`websanya`)](https://websanya.ru/): Author homepage, articles, and consulting
- [Author llms.txt](https://websanya.ru/llms.txt): Canonical author profile and bibliography
"""


def build_markdown_mirror(data: dict, lang: str) -> str:
    d = data["COPY"][lang]
    rel = data["RELEASE"]
    eco = {**data["ECOSYSTEM_LINKS"], **data["LOCALIZED_DOC_LINKS"][lang]}
    snippets = data["CODE_SNIPPETS"]
    is_ru = lang == "ru"
    page_url = RU_URL if is_ru else BASE_URL
    ver = rel["tag"]

    lines = [
        f"# muos-observer. {plain_md(d['hero']['headline'])}",
        "",
        f"> {plain_md(d['hero']['subhead'])}",
        "",
        f"{'Для портативок на muOS Andromeda 2606 и Supernova 2612.' if is_ru else 'For muOS Andromeda 2606 and Supernova 2612 handhelds.'}",
        "",
        f"- {'Каноническая страница' if is_ru else 'Canonical page'} {page_url}",
        f"- GitHub {eco['repoUrl']}",
        f"- {'Релиз' if is_ru else 'Release'} `{ver}` ({rel['date']}) {eco['releaseUrl']}",
        f"- `llms.txt` {BASE_URL}llms.txt",
        f"- {'Markdown-версия (EN)' if is_ru else 'Markdown mirror (RU)'} {(BASE_URL if is_ru else RU_URL)}index.md",
        "",
        "## Ключевые возможности" if is_ru else "## Highlights",
        "",
    ]
    for h in d["highlights"]:
        lines.append(f"- {plain_md(h['title'])} ({plain_md(h['tag'])}). {plain_md(h['body'])}")

    lines.extend([
        "",
        f"## {plain_md(d['sleepPlayground']['title'])}",
        "",
        plain_md(d["sleepPlayground"]["subhead"]),
        "",
    ])
    for pt in d["sleepPlayground"]["points"]:
        lines.append(f"- {plain_md(pt['title'])}. {plain_md(pt['body'])}")

    lines.extend([
        "",
        f"## {plain_md(d['start']['title'])}",
        "",
        plain_md(d["start"]["subhead"]),
        "",
        f"### 1. {plain_md(d['start']['step1']['title'])}",
    ])
    for key in ("docker", "native", "demo"):
        t = d["start"]["step1"]["tabs"][key]
        lines.extend([
            "",
            f"#### {plain_md(t['label'])}",
            plain_md(t["summary"]),
            "",
            "```bash",
            snippets[t["snippetKey"]],
            "```",
            "",
            plain_md(t["note"]),
        ])

    lines.extend([
        "",
        f"### 2. {plain_md(d['start']['step2']['title'])}",
    ])
    for key in ("lan", "push"):
        t = d["start"]["step2"]["tabs"][key]
        lines.extend([
            "",
            f"#### {plain_md(t['label'])}",
            plain_md(t["summary"]),
            "",
        ])
        if key == "push":
            lines.extend([plain_md(d["start"]["step2"]["muxzipSecurityNote"]), ""])
        lines.extend([
            "```bash",
            snippets[t["snippetKey"]],
            "```",
            "",
            plain_md(t["note"]),
        ])

    lines.extend([
        "",
        f"## {plain_md(d['stacks']['drawerTitle'])}",
        "",
        plain_md(d["stacks"]["drawerSub"]),
        "",
    ])
    for st in d["stacks"]["tabs"]:
        smap = data["STACK_SNIPPET_MAP"][st["id"]]
        lines.extend([
            f"### {plain_md(st['label'])}",
            plain_md(st["summary"]),
            "",
            "```yaml",
            snippets[smap["primary"]],
            "```",
            "",
        ])
        if smap.get("secondary"):
            lines.extend([
                "```bash",
                snippets[smap["secondary"]],
                "```",
                "",
            ])

    lines.extend([
        f"## {plain_md(d['comparison']['title'])}",
        "",
        f"| {plain_md(d['comparison']['columns']['criterion'])} | {plain_md(d['comparison']['columns']['observer']['name'])} | {plain_md(d['comparison']['columns']['retroshelf']['name'])} | {plain_md(d['comparison']['columns']['builtin']['name'])} |",
        "|---|---|---|---|",
    ])
    for r in d["comparison"]["rows"]:
        lines.append(f"| {plain_md(r['label'])} | {plain_md(r['observer'])} | {plain_md(r['retroshelf'])} | {plain_md(r['builtin'])} |")

    lines.extend([
        "",
        f"## {plain_md(d['hardwareAndFaq']['hardwareTitle'])}",
        "",
        plain_md(d["hardwareAndFaq"]["hardwareVerified"]),
        "",
        plain_md(d["hardwareAndFaq"]["hardwareSupported"]),
        "",
        f"### {plain_md(d['hardwareAndFaq']['nonGoalsTitle'])}",
        plain_md(d["hardwareAndFaq"]["nonGoalsBody"]),
        "",
        f"## {plain_md(d['engineering']['drawerTitle'])}",
        "",
    ])
    for c in d["engineering"]["cards"]:
        lines.append(f"- {plain_md(c['title'])} ({plain_md(c['tag'])}). {plain_md(c['body'])}")

    lines.extend([
        "",
        f"## {plain_md(d['hardwareAndFaq']['faqTitle'])}",
        "",
    ])
    for it in d["hardwareAndFaq"]["faqItems"]:
        lines.append(f"### {plain_md(it['q'])}")
        lines.append(plain_md(it["a"]))
        lines.append("")

    lines.extend([
        f"## {plain_md(d['footer']['ecosystemCard']['title'])}",
        "",
        plain_md(d["footer"]["ecosystemCard"]["body"]),
        f"- {eco['neoretroUrl']}",
        f"- {'Автор' if is_ru else 'Author'} {'Александр Гончаров' if is_ru else 'Alexander Goncharov'} (`websanya`), https://websanya.ru/",
        "",
    ])
    return "\n".join(lines)


def assert_site_hygiene(data: dict, outputs: dict[Path, str]) -> None:
    rel = data["RELEASE"]
    ver = rel["version"]
    rdate = rel["date"]

    # 1. Fail-closed CHANGELOG.md top-entry verification
    if not CHANGELOG_MD.is_file():
        raise RuntimeError(f"Missing required {CHANGELOG_MD}")
    ch_text = CHANGELOG_MD.read_text(encoding="utf-8")
    first_h2 = re.search(r"^##\s+(.+)$", ch_text, re.M)
    if not first_h2:
        raise RuntimeError("No '## ' release heading found in CHANGELOG.md")
    m = re.match(r"^\[([^\]]+)\](?:,| -)\s*(\d{4}-\d{2}-\d{2})$", first_h2.group(1).strip())
    if not m:
        raise RuntimeError(f"Unsupported top CHANGELOG.md heading format: {first_h2.group(1)!r}")
    ch_ver, ch_date = m.group(1), m.group(2)
    if ch_ver != ver:
        raise RuntimeError(f"RELEASE.version ({ver}) does not match top CHANGELOG.md version ({ch_ver})")
    if ch_date != rdate:
        raise RuntimeError(f"RELEASE.date ({rdate}) does not match top CHANGELOG.md date ({ch_date})")

    # 2. Head hygiene, title/description lengths, and forbidden typography
    for lang in ("en", "ru"):
        title = plain_md(data["COPY"][lang]["meta"]["title"])
        desc = plain_md(data["COPY"][lang]["meta"]["description"])
        if len(title) > 60:
            raise RuntimeError(f"{lang} meta.title too long ({len(title)} > 60): {title}")
        if len(desc) > 158:
            raise RuntimeError(f"{lang} meta.description too long ({len(desc)} > 158): {desc}")

    for path in (SITE_DIR / "index.html", SITE_DIR / "ru" / "index.html", SITE_DIR / "404.html"):
        content = outputs[path]
        head = content.split("</head>", 1)[0]
        for ch, name in [("\u00a0", "U+00A0"), ("\u202f", "U+202F")]:
            if ch in head:
                raise RuntimeError(f"{path.relative_to(REPO_ROOT)}: forbidden {name} inside <head>")
        for ch, name in [("\u202f", "U+202F"), ("\u2014", "em-dash"), ("ё", "ё"), ("Ё", "Ё")]:
            if ch in content:
                raise RuntimeError(f"{path.relative_to(REPO_ROOT)}: forbidden {name}")

    # 3. Verify local assets referenced in EN/RU HTML exist and OG PNGs <= 500 KB
    for rel_og in ("og-image.png", "og-image-ru.png"):
        og_path = SITE_DIR / rel_og
        if not og_path.is_file():
            raise RuntimeError(f"Missing OG image: {og_path.relative_to(REPO_ROOT)}")
        if og_path.stat().st_size > 500 * 1024:
            raise RuntimeError(f"OG image exceeds 500 KB: {og_path.relative_to(REPO_ROOT)}")

    for path, base in ((SITE_DIR / "index.html", SITE_DIR), (SITE_DIR / "ru" / "index.html", SITE_DIR / "ru")):
        for ref in re.findall(r'(?:src|href)="(assets/[^"]+|\.\./assets/[^"]+)"', outputs[path]):
            resolved = (base / ref).resolve()
            if not resolved.is_file():
                raise RuntimeError(f"{path.relative_to(REPO_ROOT)}: missing referenced asset {ref}")

    # 4. Validate strict llms.txt grammar (45-55 word quote, 1 link per bullet after ##)
    llms = outputs[SITE_DIR / "llms.txt"]
    for ch, name in [("\u202f", "U+202F"), ("\u2014", "em-dash"), ("ё", "ё"), ("Ё", "Ё")]:
        if ch in llms:
            raise RuntimeError(f"site/llms.txt: forbidden {name}")
    qm = re.search(r"^>\s+(.+)$", llms, re.M)
    if not qm:
        raise RuntimeError("site/llms.txt: missing '>' definition line")
    qwords = len(qm.group(1).split())
    if not (45 <= qwords <= 55):
        raise RuntimeError(f"site/llms.txt: quote word count {qwords} outside 45..55")
    in_h2 = False
    for line in llms.splitlines():
        if line.startswith("## "):
            in_h2 = True
            continue
        if in_h2 and line.startswith("- "):
            links = re.findall(r"\[[^\]]+\]\(https?://[^)]+\)", line)
            if len(links) != 1:
                raise RuntimeError(f"site/llms.txt: expected 1 link in bullet under ##: {line}")

    # 5. Validate pure YAML code snippets when PyYAML is available
    if yaml is not None:
        for key in YAML_SNIPPET_KEYS:
            parsed = yaml.safe_load(data["CODE_SNIPPETS"][key])
            if not isinstance(parsed, dict):
                raise RuntimeError(f"CODE_SNIPPETS.{key} did not parse as a YAML mapping")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--check", action="store_true", help="Exit non-zero if generated files differ from disk")
    args = ap.parse_args()

    data = extract_site_data()
    rel = data["RELEASE"]
    outputs = {
        SITE_DIR / "index.html": build_html(data, "en"),
        SITE_DIR / "ru" / "index.html": build_html(data, "ru"),
        SITE_DIR / "404.html": build_404_html(),
        SITE_DIR / "sitemap.xml": build_sitemap(rel["date"]),
        SITE_DIR / "llms.txt": build_llms_txt(data),
        SITE_DIR / "index.md": build_markdown_mirror(data, "en"),
        SITE_DIR / "ru" / "index.md": build_markdown_mirror(data, "ru"),
    }
    assert_site_hygiene(data, outputs)

    stale = []
    for path, content in outputs.items():
        if args.check:
            existing = path.read_text(encoding="utf-8") if path.is_file() else None
            if existing != content:
                stale.append(path)
        else:
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(content, encoding="utf-8")
            print(f"Wrote {path.relative_to(REPO_ROOT)} ({len(content.encode('utf-8'))} B)")

    if args.check:
        if stale:
            print("ERROR: Generated site files are out of date. Run `python3 scripts/build-site.py`:", file=sys.stderr)
            for p in stale:
                print(f"  - {p.relative_to(REPO_ROOT)}", file=sys.stderr)
            return 1
        print("OK: All generated site files match site/app.js and hygiene gates")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
