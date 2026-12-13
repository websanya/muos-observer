#!/usr/bin/env python3
"""Generate pre-rendered static EN/RU HTML, JSON-LD @graph, sitemap.xml, llms.txt, and Markdown mirrors
for the muos-observer landing page from the single source of truth in site/app.js.

Usage:
  python3 scripts/build-site.py          # write generated static files into site/
  python3 scripts/build-site.py --check  # verify site/ matches generated output (for CI)
"""
from __future__ import annotations

import argparse
import html
import json
import re
import subprocess
import sys
from pathlib import Path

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
RELEASE_DATE = "2026-12-09"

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
        + "\nprocess.stdout.write(JSON.stringify({ECOSYSTEM_LINKS, LOCALIZED_DOC_LINKS, PROMETHEUS_SAMPLES, CODE_SNIPPETS, STACK_SNIPPET_MAP, COPY}));\n"
    )
    raw = subprocess.check_output(["node", "-e", node_script], text=True)
    return json.loads(raw)


def e(val: str) -> str:
    return html.escape(str(val), quote=True)


def plain_md(val: str) -> str:
    return str(val).replace("\u00a0", " ").replace("\u202f", " ")


def build_json_ld(data: dict, lang: str) -> str:
    d = data["COPY"][lang]
    eco = {**data["ECOSYSTEM_LINKS"], **data["LOCALIZED_DOC_LINKS"][lang]}
    version = d["ecosystemStrip"]["releaseBadge"].lstrip("v")
    is_ru = lang == "ru"
    page_url = RU_URL if is_ru else BASE_URL
    og_img = f"{BASE_URL}og-image-ru.png" if is_ru else f"{BASE_URL}og-image.png"
    neo_link = NEORETRO_RU_URL if is_ru else NEORETRO_URL

    if is_ru:
        sw_desc = (
            "Локальный Go-сервис со встроенным SQLite для консолей на muOS (MustardOS) Andromeda 2606.0+: "
            "учет игрового времени, синхронизация RetroAchievements Web API v1, итоговые карточки 1080x1350 (в стиле Wrapped) "
            "и телеметрия ночного разряда батареи во сне (Web UI, Prometheus, Grafana, Zabbix, Loki) "
            "без облака и без записи на microSD."
        )
        sw_features = [
            "Идемпотентный учет игровых сессий из tracker.json в локальном SQLite без облачных аккаунтов",
            "Итоговые карточки 1080x1350 (SVG/PNG) с обложками игр в 3 визуальных темах",
            "Встроенная синхронизация RetroAchievements Web API v1 (открытые, пройденные и закрытые на 100% наборы)",
            "Измерение разряда батареи во сне в %/ч с фильтрами перезагрузок, зарядки и плат без RTC",
            "Нулевая запись на microSD консоли: опрос RAM по локальной сети или HTTPS-пуш .muxzip с буфером в /tmp",
            "Ограниченная кардинальность метрик Prometheus /metrics, пресеты Grafana Infinity, шаблоны Zabbix и логи Loki",
        ]
        sw_req = "ПК, Raspberry Pi или NAS с Go-бинарником или Docker; консоль на muOS Andromeda 2606.0+ с включенным Web Dashboard"
    else:
        sw_desc = (
            "Self-hosted Go and pure-Go SQLite playtime tracker, RetroAchievements Web API v1 sync, "
            "1080x1350 shareable summary card (Wrapped style) generator, and sleep battery drain telemetry collector "
            "(Web UI, Prometheus, Grafana, Zabbix, Loki) for muOS (MustardOS) Andromeda handhelds."
        )
        sw_features = [
            "Idempotent playtime tracking from muOS tracker.json stored in local SQLite with zero cloud accounts",
            "1080x1350 SVG/PNG shareable summary cards (Wrapped style) with cover art and 3 visual themes",
            "Built-in RetroAchievements Web API v1 sync for unlocked, beaten, and mastered game progress",
            "Overnight sleep battery drain measurement in %/h with reboot, charging, and no-RTC guards",
            "Zero handheld microSD writes via LAN RAM polling or /tmp-buffered travel HTTPS push (.muxzip)",
            "Bounded-cardinality Prometheus /metrics, Grafana Infinity presets, Zabbix templates, and Loki logs",
        ]
        sw_req = "PC, Raspberry Pi, or NAS running Go binary or Docker; handheld running muOS Andromeda 2606.0+ with Web Dashboard enabled"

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
                "description": sw_desc,
                "url": BASE_URL,
                "applicationCategory": "DeveloperApplication",
                "applicationSubCategory": "Observability, Retro Gaming Telemetry",
                "operatingSystem": "Linux, macOS, Windows, Docker (collects from muOS Andromeda 2606.0+)",
                "softwareVersion": version,
                "fileSize": "12MB",
                "datePublished": PUBLISHED_DATE,
                "dateModified": RELEASE_DATE,
                "license": eco["licenseUrl"],
                "codeRepository": eco["repoUrl"],
                "programmingLanguage": "Go",
                "downloadUrl": eco["releaseUrl"],
                "installUrl": f"{page_url}#start",
                "softwareRequirements": sw_req,
                "softwareHelp": {"@type": "WebPage", "url": eco["docsArchUrl"]},
                "author": {"@id": PERSON_ID},
                "offers": {"@type": "Offer", "price": "0", "priceCurrency": "USD"},
                "screenshot": [
                    og_img,
                    f"{BASE_URL}assets/wrapped-preview-rg40xxh.webp",
                ],
                "featureList": sw_features,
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
                        "text": plain_md(d["start"]["step1"]["tabs"]["demo"]["summary"]),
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
    return json.dumps(graph, ensure_ascii=False, indent=2).replace("</", "<\\/")


def build_html(data: dict, lang: str) -> str:
    is_ru = lang == "ru"
    d = data["COPY"][lang]
    eco = {**data["ECOSYSTEM_LINKS"], **data["LOCALIZED_DOC_LINKS"][lang]}
    snippets = data["CODE_SNIPPETS"]
    prom_awake = data["PROMETHEUS_SAMPLES"]["awake"]
    prefix = "../" if is_ru else ""
    page_url = RU_URL if is_ru else BASE_URL
    md_url = f"{RU_URL}index.md" if is_ru else f"{BASE_URL}index.md"
    og_img = f"{BASE_URL}og-image-ru.png" if is_ru else f"{BASE_URL}og-image.png"
    og_alt = (
        "muos-observer для muOS Andromeda: локальный трекер игр, итоговая карточка 1080x1350 и телеметрия батареи во сне"
        if is_ru
        else "muos-observer for muOS Andromeda showing 1080x1350 shareable summary card, RetroAchievements, and sleep drain telemetry"
    )
    wrapped_alt = (
        "Пример итоговой карточки 1080x1350 из muos-observer для Anbernic RG40XX H с прогрессом RetroAchievements и расходом во сне"
        if is_ru
        else "Sample 1080x1350 shareable summary card generated by muos-observer for Anbernic RG40XX H with RetroAchievements and sleep drain"
    )
    og_locale = "ru_RU" if is_ru else "en_US"
    og_locale_alt = "en_US" if is_ru else "ru_RU"
    skip_label = "Перейти к основному содержимому" if is_ru else "Skip to main content"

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

    # Pre-rendered Prometheus awake sample lines
    prom_html = "\n".join(
        f'<span class="prom-line{" " + line["cls"] if line.get("cls") else ""}">{e(line["text"])}</span>'
        for line in prom_awake
    )

    # Pre-rendered default Run/Connect/Stack panels
    run_demo = d["start"]["step1"]["tabs"]["demo"]
    run_bullets_html = "\n".join(f"                  <li>{e(b)}</li>" for b in run_demo["bullets"])
    run_code = e(snippets[run_demo["snippetKey"]])

    conn_lan = d["start"]["step2"]["tabs"]["lan"]
    conn_bullets_html = "\n".join(f"                  <li>{e(b)}</li>" for b in conn_lan["bullets"])
    conn_code = e(snippets[conn_lan["snippetKey"]])

    stack_prom = d["stacks"]["tabs"][0]
    stack_bullets_html = "\n".join(f"                    <li>{e(b)}</li>" for b in stack_prom["bullets"])
    stack_code = e(snippets[data["STACK_SNIPPET_MAP"][stack_prom["id"]]])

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

    # Pre-rendered 8 FAQs (first item open by default, matching app.js)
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
        f'                <span class="mono-pill" data-i18n="engineering.cards.{idx}.tag">{e(c["tag"])}</span>\n'
        f'                <h3 data-i18n="engineering.cards.{idx}.title">{e(c["title"])}</h3>\n'
        f'                <p data-i18n="engineering.cards.{idx}.body">{e(c["body"])}</p>\n'
        f"              </article>"
        for idx, c in enumerate(d["engineering"]["cards"])
    )

    w = d["sleepPlayground"]["widget"]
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
  <meta property="og:image:alt" content="{e(og_alt)}">
  <meta name="twitter:card" content="summary_large_image">
  <meta name="twitter:title" content="{e(meta_title)}">
  <meta name="twitter:description" content="{e(meta_desc)}">
  <meta name="twitter:image" content="{og_img}">
  <meta name="twitter:image:alt" content="{e(og_alt)}">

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
  <a class="skip-link" href="#main-content">{e(skip_label)}</a>

  <!-- 1. Top Ecosystem Strip -->
  <div class="ecosystem-strip">
    <div class="container ecosystem-inner">
      <div class="ecosystem-left">
        <span class="eco-kicker" data-i18n="ecosystemStrip.label">{e(d["ecosystemStrip"]["label"])}</span>
        <a class="eco-link" data-eco-link="neoretroUrl" href="{e(eco["neoretroUrl"])}" target="_blank" rel="noopener noreferrer">
          <span data-i18n="ecosystemStrip.linkText">{e(d["ecosystemStrip"]["linkText"])}</span>
          <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square" aria-hidden="true">
            <path d="M5 11L11 5M6 5h5v5"/>
          </svg>
        </a>
      </div>
      <div class="ecosystem-badges" role="group" aria-label="Project metadata">
        <span class="mono-pill" data-i18n="ecosystemStrip.releaseBadge">{e(d["ecosystemStrip"]["releaseBadge"])}</span>
        <span class="mono-pill" data-i18n="ecosystemStrip.licenseBadge">{e(d["ecosystemStrip"]["licenseBadge"])}</span>
        <span class="mono-pill pill-jade" data-i18n="ecosystemStrip.privacyBadge">{e(d["ecosystemStrip"]["privacyBadge"])}</span>
      </div>
    </div>
  </div>

  <!-- 2. Sticky Header -->
  <header class="site-header">
    <div class="container header-inner">
      <a class="brand" href="#top" aria-label="muos-observer home">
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

      <nav class="main-nav" aria-label="Primary navigation">
        <a href="#wrapped-demo" data-i18n="nav.links.wrapped">{e(d["nav"]["links"]["wrapped"])}</a>
        <a href="#sleep-telemetry" data-i18n="nav.links.sleep">{e(d["nav"]["links"]["sleep"])}</a>
        <a href="#start" data-i18n="nav.links.start">{e(d["nav"]["links"]["start"])}</a>
        <a href="#compare" data-i18n="nav.links.compare">{e(d["nav"]["links"]["compare"])}</a>
      </nav>

      <div class="header-controls">
        <nav class="segmented" aria-label="Language">
          {lang_nav}
        </nav>

        <div class="segmented theme-switch" role="group" aria-label="Theme">
          <button type="button" class="seg-btn" data-theme-btn="system" aria-pressed="true" title="{e(d['nav']['themeOptions']['system'])}">
            <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="square" aria-hidden="true">
              <rect x="2" y="3" width="12" height="8" rx="1"/>
              <path d="M5 13h6M8 11v2"/>
            </svg>
            <span class="seg-label" data-i18n="nav.themeOptions.system">{e(d["nav"]["themeOptions"]["system"])}</span>
          </button>
          <button type="button" class="seg-btn" data-theme-btn="light" aria-pressed="false" title="{e(d['nav']['themeOptions']['light'])}">
            <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="square" aria-hidden="true">
              <circle cx="8" cy="8" r="3"/>
              <path d="M8 1.5v2M8 12.5v2M1.5 8h2M12.5 8h2M3.4 3.4l1.4 1.4M11.2 11.2l1.4 1.4M12.6 3.4l-1.4 1.4M4.8 11.2l-1.4 1.4"/>
            </svg>
            <span class="seg-label" data-i18n="nav.themeOptions.light">{e(d["nav"]["themeOptions"]["light"])}</span>
          </button>
          <button type="button" class="seg-btn" data-theme-btn="dark" aria-pressed="false" title="{e(d['nav']['themeOptions']['dark'])}">
            <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="square" aria-hidden="true">
              <path d="M12.8 10.2A5.5 5.5 0 0 1 5.8 3.2a5.5 5.5 0 1 0 7 7Z"/>
            </svg>
            <span class="seg-label" data-i18n="nav.themeOptions.dark">{e(d["nav"]["themeOptions"]["dark"])}</span>
          </button>
        </div>

        <a class="btn btn-icon" data-eco-link="repoUrl" href="{e(eco["repoUrl"])}" target="_blank" rel="noopener noreferrer" aria-label="GitHub">
          <svg class="icon-16" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true">
            <path d="M8 0.5a7.5 7.5 0 0 0-2.37 14.62c.38.07.52-.16.52-.36v-1.27c-2.1.46-2.54-1.01-2.54-1.01-.34-.87-.84-1.1-.84-1.1-.69-.47.05-.46.05-.46.76.05 1.16.78 1.16.78.68 1.16 1.78.83 2.21.63.07-.49.27-.83.49-1.02-1.68-.19-3.44-.84-3.44-3.73 0-.82.3-1.5.78-2.03-.08-.19-.34-.96.07-2 0 0 .64-.2 2.09.78a7.2 7.2 0 0 1 3.8 0c1.45-.98 2.09-.78 2.09-.78.41 1.04.15 1.81.07 2 .49.53.78 1.21.78 2.03 0 2.9-1.76 3.54-3.45 3.73.28.24.52.71.52 1.43v2.12c0 .2.14.44.52.36A7.5 7.5 0 0 0 8 0.5Z"/>
          </svg>
          <span class="gh-label" data-i18n="nav.githubLabel">{e(d["nav"]["githubLabel"])}</span>
        </a>
      </div>
    </div>
  </header>

  <main id="main-content">
    <!-- 3. Focused Hero + Interactive Wrapped Card -->
    <section id="top" class="section hero-section">
      <div class="container hero-grid">
        <div class="hero-copy">
          <p class="kicker-pill" data-i18n="hero.kicker">{e(d["hero"]["kicker"])}</p>
          <h1 class="hero-title" data-i18n="hero.headline">{e(d["hero"]["headline"])}</h1>
          <p class="hero-lead" data-i18n="hero.subhead">{e(d["hero"]["subhead"])}</p>

          <ul class="fact-chips" aria-label="Key technical specs">
            <li class="fact-chip chip-jade" data-i18n="hero.facts.0">{e(d["hero"]["facts"][0])}</li>
            <li class="fact-chip" data-i18n="hero.facts.1">{e(d["hero"]["facts"][1])}</li>
            <li class="fact-chip" data-i18n="hero.facts.2">{e(d["hero"]["facts"][2])}</li>
          </ul>

          <div class="cta-row">
            <a href="#start" class="btn btn-primary" data-i18n="hero.ctaPrimary">{e(d["hero"]["ctaPrimary"])}</a>
            <a class="btn btn-secondary" data-eco-link="repoUrl" href="{e(eco["repoUrl"])}" target="_blank" rel="noopener noreferrer">
              <span data-i18n="hero.ctaRepo">{e(d["hero"]["ctaRepo"])}</span>
              <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square" aria-hidden="true">
                <path d="M5 11L11 5M6 5h5v5"/>
              </svg>
            </a>
          </div>

          <p class="hero-hint">
            <span data-i18n="hero.demoHintPrefix">{e(d["hero"]["demoHintPrefix"])}</span>
            <a href="#start" id="hero-demo-link" data-i18n="hero.demoHintLink">{e(d["hero"]["demoHintLink"])}</a>
          </p>
        </div>

        <!-- Streamlined Interactive Gaming Wrapped Card -->
        <aside id="wrapped-demo" class="hw-card wrapped-card" aria-labelledby="wrapped-heading">
          <div class="hw-bar">
            <div class="hw-bar-left">
              <span class="hw-led led-jade" aria-hidden="true"></span>
              <span class="hw-bar-eyebrow" id="wrapped-heading" data-i18n="wrappedPlayground.eyebrow">{e(d["wrappedPlayground"]["eyebrow"])}</span>
            </div>
            <span class="hw-bar-tag">1080x1350 SVG</span>
          </div>

          <div class="hw-body">
            <div class="wrapped-stage" id="wrapped-svg-stage" aria-live="polite">
              <img src="{prefix}assets/wrapped-preview-rg40xxh.webp" width="540" height="675" alt="{e(wrapped_alt)}" fetchpriority="high" decoding="async">
            </div>

            <div class="playground-controls">
              <div class="control-group">
                <span class="control-label" id="wrapped-style-label" data-i18n="wrappedPlayground.styleLabel">{e(d["wrappedPlayground"]["styleLabel"])}</span>
                <div class="segmented seg-wrap" role="group" aria-labelledby="wrapped-style-label">
                  <button type="button" class="seg-btn" data-wrapped-theme="midnight" aria-pressed="true" data-i18n="wrappedPlayground.styles.midnight">{e(d["wrappedPlayground"]["styles"]["midnight"])}</button>
                  <button type="button" class="seg-btn" data-wrapped-theme="daylight" aria-pressed="false" data-i18n="wrappedPlayground.styles.daylight">{e(d["wrappedPlayground"]["styles"]["daylight"])}</button>
                  <button type="button" class="seg-btn" data-wrapped-theme="default" aria-pressed="false" data-i18n="wrappedPlayground.styles.default">{e(d["wrappedPlayground"]["styles"]["default"])}</button>
                </div>
              </div>

              <div class="control-group">
                <span class="control-label" id="wrapped-period-label" data-i18n="wrappedPlayground.periodLabel">{e(d["wrappedPlayground"]["periodLabel"])}</span>
                <div class="segmented seg-wrap" role="group" aria-labelledby="wrapped-period-label">
                  <button type="button" class="seg-btn" data-wrapped-period="all" aria-pressed="true" data-i18n="wrappedPlayground.periods.all">{e(d["wrappedPlayground"]["periods"]["all"])}</button>
                  <button type="button" class="seg-btn" data-wrapped-period="year" aria-pressed="false" data-i18n="wrappedPlayground.periods.year">{e(d["wrappedPlayground"]["periods"]["year"])}</button>
                  <button type="button" class="seg-btn" data-wrapped-period="30d" aria-pressed="false" data-i18n="wrappedPlayground.periods.30d">{e(d["wrappedPlayground"]["periods"]["30d"])}</button>
                </div>
              </div>

              <div class="control-group">
                <span class="control-label" id="wrapped-device-label" data-i18n="wrappedPlayground.deviceLabel">{e(d["wrappedPlayground"]["deviceLabel"])}</span>
                <div class="segmented seg-wrap" role="group" aria-labelledby="wrapped-device-label">
                  <button type="button" class="seg-btn" data-wrapped-device="rg40xxh" aria-pressed="true" data-i18n="wrappedPlayground.devices.rg40xxh">{e(d["wrappedPlayground"]["devices"]["rg40xxh"])}</button>
                  <button type="button" class="seg-btn" data-wrapped-device="rg35xxsp" aria-pressed="false" data-i18n="wrappedPlayground.devices.rg35xxsp">{e(d["wrappedPlayground"]["devices"]["rg35xxsp"])}</button>
                  <button type="button" class="seg-btn" data-wrapped-device="all" aria-pressed="false" data-i18n="wrappedPlayground.devices.all">{e(d["wrappedPlayground"]["devices"]["all"])}</button>
                </div>
              </div>
            </div>

            <div class="wrapped-actions">
              <button type="button" class="btn btn-primary btn-sm" id="btn-download-png">
                <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square" aria-hidden="true">
                  <path d="M8 2v8M4.5 7.5L8 11l3.5-3.5M2 13.5h12"/>
                </svg>
                <span data-i18n="wrappedPlayground.downloadPng">{e(d["wrappedPlayground"]["downloadPng"])}</span>
              </button>
              <button type="button" class="btn btn-secondary btn-sm" id="btn-download-svg">
                <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square" aria-hidden="true">
                  <path d="M8 2v8M4.5 7.5L8 11l3.5-3.5M2 13.5h12"/>
                </svg>
                <span data-i18n="wrappedPlayground.downloadSvg">{e(d["wrappedPlayground"]["downloadSvg"])}</span>
              </button>
            </div>

            <p class="caption-note" id="wrapped-period-note" hidden data-i18n="wrappedPlayground.periodHistoryNote">{e(d["wrappedPlayground"]["periodHistoryNote"])}</p>
            <p class="caption-note muted" data-i18n="wrappedPlayground.syntheticNote">{e(d["wrappedPlayground"]["syntheticNote"])}</p>
          </div>
        </aside>
      </div>
    </section>

    <!-- 4. Three Core Capabilities (Including RetroAchievements) -->
    <section id="highlights" class="section highlights-section band-alt">
      <div class="container">
        <div class="highlights-grid">
          <article class="panel-card highlight-card">
            <span class="mono-pill pill-accent" data-i18n="highlights.0.tag">{e(d["highlights"][0]["tag"])}</span>
            <h2 data-i18n="highlights.0.title">{e(d["highlights"][0]["title"])}</h2>
            <p data-i18n="highlights.0.body">{e(d["highlights"][0]["body"])}</p>
          </article>
          <article class="panel-card highlight-card">
            <span class="mono-pill pill-jade" data-i18n="highlights.1.tag">{e(d["highlights"][1]["tag"])}</span>
            <h2 data-i18n="highlights.1.title">{e(d["highlights"][1]["title"])}</h2>
            <p data-i18n="highlights.1.body">{e(d["highlights"][1]["body"])}</p>
          </article>
          <article class="panel-card highlight-card">
            <span class="mono-pill pill-cobalt" data-i18n="highlights.2.tag">{e(d["highlights"][2]["tag"])}</span>
            <h2 data-i18n="highlights.2.title">{e(d["highlights"][2]["title"])}</h2>
            <p data-i18n="highlights.2.body">{e(d["highlights"][2]["body"])}</p>
          </article>
        </div>
      </div>
    </section>

    <!-- 5. Interactive Sleep Section -->
    <section id="sleep-telemetry" class="section">
      <div class="container sleep-grid">
        <div class="sleep-copy">
          <p class="eyebrow" data-i18n="sleepPlayground.eyebrow">{e(d["sleepPlayground"]["eyebrow"])}</p>
          <h2 class="section-title" data-i18n="sleepPlayground.title">{e(d["sleepPlayground"]["title"])}</h2>
          <p class="section-subhead" data-i18n="sleepPlayground.subhead">{e(d["sleepPlayground"]["subhead"])}</p>

          <div class="accent-stack">
            <article class="accent-card accent-jade">
              <h3 data-i18n="sleepPlayground.points.0.title">{e(d["sleepPlayground"]["points"][0]["title"])}</h3>
              <p data-i18n="sleepPlayground.points.0.body">{e(d["sleepPlayground"]["points"][0]["body"])}</p>
            </article>
            <article class="accent-card accent-gold">
              <h3 data-i18n="sleepPlayground.points.1.title">{e(d["sleepPlayground"]["points"][1]["title"])}</h3>
              <p data-i18n="sleepPlayground.points.1.body">{e(d["sleepPlayground"]["points"][1]["body"])}</p>
            </article>
            <article class="accent-card accent-cobalt">
              <h3 data-i18n="sleepPlayground.points.2.title">{e(d["sleepPlayground"]["points"][2]["title"])}</h3>
              <p data-i18n="sleepPlayground.points.2.body">{e(d["sleepPlayground"]["points"][2]["body"])}</p>
            </article>
          </div>
        </div>

        <div class="hw-card sleep-widget" id="sleep-widget" data-state="awake">
          <div class="hw-bar">
            <div class="hw-bar-left">
              <span class="hw-led" id="sleep-led" aria-hidden="true"></span>
              <span class="hw-bar-eyebrow" data-i18n="sleepPlayground.widget.title">{e(w["title"])}</span>
            </div>
            <span class="status-pill" id="sleep-status-pill" data-i18n="sleepPlayground.widget.statusOnline">{e(w["statusOnline"])}</span>
          </div>

          <div class="hw-body">
            <div class="sleep-toolbar">
              <p class="device-meta" data-i18n="sleepPlayground.widget.deviceMeta">{e(w["deviceMeta"])}</p>
              <button type="button" class="btn btn-primary btn-sm" id="btn-toggle-sleep" aria-pressed="false">
                <svg class="icon-14" id="sleep-btn-icon" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square" aria-hidden="true">
                  <path d="M12.5 10A5.2 5.2 0 0 1 6 3.5a5.2 5.2 0 1 0 6.5 6.5Z"/>
                </svg>
                <span id="sleep-btn-label" data-i18n="sleepPlayground.widget.toggleToSleep">{e(w["toggleToSleep"])}</span>
              </button>
            </div>

            <dl class="kv-grid" aria-live="polite">
              <div class="kv-item">
                <dt data-i18n="sleepPlayground.widget.fields.battery">{e(w["fields"]["battery"])}</dt>
                <dd data-sleep-field="battery">{e(w["awakeValues"]["battery"])}</dd>
              </div>
              <div class="kv-item">
                <dt data-i18n="sleepPlayground.widget.fields.socTemp">{e(w["fields"]["socTemp"])}</dt>
                <dd data-sleep-field="socTemp">{e(w["awakeValues"]["socTemp"])}</dd>
              </div>
              <div class="kv-item">
                <dt data-i18n="sleepPlayground.widget.fields.wifi">{e(w["fields"]["wifi"])}</dt>
                <dd data-sleep-field="wifi">{e(w["awakeValues"]["wifi"])}</dd>
              </div>
              <div class="kv-item">
                <dt data-i18n="sleepPlayground.widget.fields.sleepDrain">{e(w["fields"]["sleepDrain"])}</dt>
                <dd data-sleep-field="sleepDrain">{e(w["awakeValues"]["sleepDrain"])}</dd>
              </div>
              <div class="kv-item kv-wide">
                <dt data-i18n="sleepPlayground.widget.fields.nowPlaying">{e(w["fields"]["nowPlaying"])}</dt>
                <dd data-sleep-field="nowPlaying">{e(w["awakeValues"]["nowPlaying"])}</dd>
              </div>
            </dl>

            <div class="subpanel">
              <div class="subpanel-head">
                <span class="subpanel-title" data-i18n="sleepPlayground.widget.sparklineTitle">{e(w["sparklineTitle"])}</span>
                <span class="mono-tag" id="sparkline-badge">{e(w["sparklineAwakeBadge"])}</span>
              </div>
              <div id="sparkline-container" class="sparkline-wrap"></div>
              <p class="caption-note" id="sparkline-caption" data-i18n="sleepPlayground.widget.sparklineAwakeCaption">{e(w["sparklineAwakeCaption"])}</p>
            </div>

            <details class="inline-details">
              <summary>
                <span data-i18n="sleepPlayground.widget.metricsSummary">{e(w["metricsSummary"])}</span>
                <span class="mono-tag" id="metrics-count-tag">{e(w["metricsAwakeCount"])}</span>
              </summary>
              <div class="inline-details-body">
                <pre class="metrics-code"><code id="metrics-output">{prom_html}</code></pre>
                <p class="caption-note" id="metrics-annotation" data-i18n="sleepPlayground.widget.metricsAwakeAnnotation">{e(w["metricsAwakeAnnotation"])}</p>
              </div>
            </details>
          </div>
        </div>
      </div>
    </section>

    <!-- 6. Simple 2-Step Start -->
    <section id="start" class="section band-alt">
      <div class="container">
        <div class="section-head">
          <p class="eyebrow" data-i18n="start.eyebrow">{e(d["start"]["eyebrow"])}</p>
          <h2 class="section-title" data-i18n="start.title">{e(d["start"]["title"])}</h2>
          <p class="section-subhead" data-i18n="start.subhead">{e(d["start"]["subhead"])}</p>
        </div>

        <div class="start-steps">
          <div class="panel-card">
            <div class="start-card-head">
              <div class="start-card-title-wrap">
                <span class="step-num">01</span>
                <h3 class="card-title" data-i18n="start.step1.title">{e(d["start"]["step1"]["title"])}</h3>
              </div>
              <div class="mode-tabs" role="tablist" aria-label="Server run mode">
                <button type="button" class="mode-tab" role="tab" id="tab-run-demo" aria-selected="true" aria-controls="run-panel" data-run-tab="demo" data-i18n="start.step1.tabs.demo.label">{e(d["start"]["step1"]["tabs"]["demo"]["label"])}</button>
                <button type="button" class="mode-tab" role="tab" id="tab-run-real" aria-selected="false" aria-controls="run-panel" tabindex="-1" data-run-tab="real" data-i18n="start.step1.tabs.real.label">{e(d["start"]["step1"]["tabs"]["real"]["label"])}</button>
              </div>
            </div>

            <div class="start-panel-grid" id="run-panel" role="tabpanel" aria-labelledby="tab-run-demo">
              <div class="start-panel-copy">
                <p class="card-summary" id="run-summary">{e(run_demo["summary"])}</p>
                <ul class="bullet-list" id="run-bullets">
{run_bullets_html}
                </ul>
              </div>

              <div class="terminal-card">
                <div class="terminal-header">
                  <span class="terminal-title" id="run-snippet-label">{e(run_demo["snippetLabel"])}</span>
                  <button type="button" class="btn-copy" id="run-copy-btn" data-copy-key="{e(run_demo['snippetKey'])}">
                    <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="square" aria-hidden="true">
                      <rect x="5" y="5" width="9" height="9" rx="1"/>
                      <path d="M3 11H2V2h9v1"/>
                    </svg>
                    <span class="copy-label" data-i18n="hero.copyButton">{e(d["hero"]["copyButton"])}</span>
                  </button>
                </div>
                <pre class="terminal-code"><code id="run-code">{run_code}</code></pre>
                <p class="terminal-note" id="run-note">{e(run_demo["note"])}</p>
              </div>
            </div>
          </div>

          <div class="panel-card" id="muxzip-install">
            <div class="start-card-head">
              <div class="start-card-title-wrap">
                <span class="step-num">02</span>
                <h3 class="card-title" data-i18n="start.step2.title">{e(d["start"]["step2"]["title"])}</h3>
              </div>
              <div class="mode-tabs" role="tablist" aria-label="Handheld connection mode">
                <button type="button" class="mode-tab" role="tab" id="tab-connect-lan" aria-selected="true" aria-controls="connect-panel" data-connect-tab="lan" data-i18n="start.step2.tabs.lan.label">{e(d["start"]["step2"]["tabs"]["lan"]["label"])}</button>
                <button type="button" class="mode-tab" role="tab" id="tab-connect-push" aria-selected="false" aria-controls="connect-panel" tabindex="-1" data-connect-tab="push" data-i18n="start.step2.tabs.push.label">{e(d["start"]["step2"]["tabs"]["push"]["label"])}</button>
              </div>
            </div>

            <div class="start-panel-grid" id="connect-panel" role="tabpanel" aria-labelledby="tab-connect-lan">
              <div class="start-panel-copy">
                <p class="card-summary" id="connect-summary">{e(conn_lan["summary"])}</p>
                <ul class="bullet-list" id="connect-bullets">
{conn_bullets_html}
                </ul>
                <div class="security-callout" id="connect-security-note" hidden>
                  <svg class="icon-16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="square" aria-hidden="true">
                    <rect x="3" y="7" width="10" height="7" rx="1"/>
                    <path d="M5 7V5a3 3 0 0 1 6 0v2"/>
                  </svg>
                  <p data-i18n="start.step2.muxzipSecurityNote">{e(d["start"]["step2"]["muxzipSecurityNote"])}</p>
                </div>
              </div>

              <div class="terminal-card">
                <div class="terminal-header">
                  <span class="terminal-title" id="connect-snippet-label">{e(conn_lan["snippetLabel"])}</span>
                  <button type="button" class="btn-copy" id="connect-copy-btn" data-copy-key="{e(conn_lan['snippetKey'])}">
                    <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="square" aria-hidden="true">
                      <rect x="5" y="5" width="9" height="9" rx="1"/>
                      <path d="M3 11H2V2h9v1"/>
                    </svg>
                    <span class="copy-label" data-i18n="hero.copyButton">{e(d["hero"]["copyButton"])}</span>
                  </button>
                </div>
                <pre class="terminal-code"><code id="connect-code">{conn_code}</code></pre>
                <p class="terminal-note" id="connect-note">{e(conn_lan["note"])}</p>
              </div>
            </div>
          </div>
        </div>

        <details class="advanced-drawer" id="stacks">
          <summary>
            <span class="drawer-summary-copy">
              <span class="drawer-title" data-i18n="stacks.drawerTitle">{e(d["stacks"]["drawerTitle"])}</span>
              <span class="drawer-sub" data-i18n="stacks.drawerSub">{e(d["stacks"]["drawerSub"])}</span>
            </span>
            <span class="faq-toggle-icon" aria-hidden="true"></span>
          </summary>
          <div class="drawer-body">
            <div class="stack-tabs" role="tablist" aria-label="Monitoring presets">
              <button type="button" class="stack-tab" role="tab" id="tab-prometheus" aria-selected="true" aria-controls="stack-panel" data-stack-tab="prometheus">
                <span class="tab-audience" data-i18n="stacks.tabs.0.audience">{e(d["stacks"]["tabs"][0]["audience"])}</span>
                <span class="tab-label" data-i18n="stacks.tabs.0.label">{e(d["stacks"]["tabs"][0]["label"])}</span>
              </button>
              <button type="button" class="stack-tab" role="tab" id="tab-zabbix" aria-selected="false" aria-controls="stack-panel" tabindex="-1" data-stack-tab="zabbix">
                <span class="tab-audience" data-i18n="stacks.tabs.1.audience">{e(d["stacks"]["tabs"][1]["audience"])}</span>
                <span class="tab-label" data-i18n="stacks.tabs.1.label">{e(d["stacks"]["tabs"][1]["label"])}</span>
              </button>
              <button type="button" class="stack-tab" role="tab" id="tab-pushloki" aria-selected="false" aria-controls="stack-panel" tabindex="-1" data-stack-tab="pushloki">
                <span class="tab-audience" data-i18n="stacks.tabs.2.audience">{e(d["stacks"]["tabs"][2]["audience"])}</span>
                <span class="tab-label" data-i18n="stacks.tabs.2.label">{e(d["stacks"]["tabs"][2]["label"])}</span>
              </button>
            </div>

            <div class="hw-card stack-panel" id="stack-panel" role="tabpanel" aria-labelledby="tab-prometheus">
              <div class="hw-bar">
                <div class="hw-bar-left">
                  <span class="hw-led led-cobalt" aria-hidden="true"></span>
                  <span class="hw-bar-eyebrow" id="stack-audience">{e(stack_prom["audience"])}</span>
                </div>
                <span class="hw-bar-tag" id="stack-preset-note">{e(stack_prom["presetNote"])}</span>
              </div>
              <div class="hw-body stack-panel-grid">
                <div class="stack-details">
                  <h3 class="card-title" id="stack-title">{e(stack_prom["title"])}</h3>
                  <p class="card-summary" id="stack-summary">{e(stack_prom["summary"])}</p>
                  <ul class="bullet-list" id="stack-bullets">
{stack_bullets_html}
                  </ul>
                </div>

                <div class="terminal-card stack-terminal">
                  <div class="terminal-header">
                    <span class="terminal-title" id="stack-snippet-label">{e(stack_prom["snippetLabel"])}</span>
                    <button type="button" class="btn-copy" id="stack-copy-btn" data-copy-key="stackPrometheus">
                      <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="square" aria-hidden="true">
                        <rect x="5" y="5" width="9" height="9" rx="1"/>
                        <path d="M3 11H2V2h9v1"/>
                      </svg>
                      <span class="copy-label" data-i18n="hero.copyButton">{e(d["hero"]["copyButton"])}</span>
                    </button>
                  </div>
                  <pre class="terminal-code"><code id="stack-code">{stack_code}</code></pre>
                </div>
              </div>
            </div>
          </div>
        </details>
      </div>
    </section>

    <!-- 7. Honest Comparison Table -->
    <section id="compare" class="section">
      <div class="container">
        <div class="section-head">
          <p class="eyebrow" data-i18n="comparison.eyebrow">{e(d["comparison"]["eyebrow"])}</p>
          <h2 class="section-title" data-i18n="comparison.title">{e(d["comparison"]["title"])}</h2>
          <p class="section-subhead" data-i18n="comparison.subhead">{e(d["comparison"]["subhead"])}</p>
        </div>

        <div class="table-frame">
          <table class="compare-table">
            <thead>
              <tr>
                <th scope="col" class="col-criterion" data-i18n="comparison.columns.criterion">{e(d["comparison"]["columns"]["criterion"])}</th>
                <th scope="col" class="col-observer">
                  <span class="th-name" data-i18n="comparison.columns.observer.name">{e(d["comparison"]["columns"]["observer"]["name"])}</span>
                  <span class="mono-pill pill-jade" data-i18n="comparison.columns.observer.badge">{e(d["comparison"]["columns"]["observer"]["badge"])}</span>
                </th>
                <th scope="col">
                  <span class="th-name" data-i18n="comparison.columns.retroshelf.name">{e(d["comparison"]["columns"]["retroshelf"]["name"])}</span>
                  <span class="mono-pill" data-i18n="comparison.columns.retroshelf.badge">{e(d["comparison"]["columns"]["retroshelf"]["badge"])}</span>
                </th>
                <th scope="col">
                  <span class="th-name" data-i18n="comparison.columns.builtin.name">{e(d["comparison"]["columns"]["builtin"]["name"])}</span>
                  <span class="mono-pill" data-i18n="comparison.columns.builtin.badge">{e(d["comparison"]["columns"]["builtin"]["badge"])}</span>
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

    <!-- 8. Tested Hardware, FAQ & Under the Hood -->
    <section id="faq" class="section band-alt">
      <div class="container">
        <div class="faq-grid">
          <div class="panel-card hardware-card">
            <span class="mono-pill pill-jade">2606.0_ANDROMEDA</span>
            <h2 class="card-title" data-i18n="hardwareAndFaq.hardwareTitle">{e(d["hardwareAndFaq"]["hardwareTitle"])}</h2>
            <p class="card-summary" data-i18n="hardwareAndFaq.hardwareVerified">{e(d["hardwareAndFaq"]["hardwareVerified"])}</p>
            <p class="card-summary" data-i18n="hardwareAndFaq.hardwareSupported">{e(d["hardwareAndFaq"]["hardwareSupported"])}</p>

            <div class="terminal-card probe-terminal">
              <div class="terminal-header">
                <span class="terminal-title" data-i18n="hardwareAndFaq.probeTitle">{e(d["hardwareAndFaq"]["probeTitle"])}</span>
                <button type="button" class="btn-copy" data-copy-key="probeDump">
                  <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="square" aria-hidden="true">
                    <rect x="5" y="5" width="9" height="9" rx="1"/>
                    <path d="M3 11H2V2h9v1"/>
                  </svg>
                  <span class="copy-label" data-i18n="hero.copyButton">{e(d["hero"]["copyButton"])}</span>
                </button>
              </div>
              <pre class="terminal-code"><code id="code-probeDump">{e(snippets["probeDump"])}</code></pre>
              <p class="terminal-note" data-i18n="hardwareAndFaq.probeNote">{e(d["hardwareAndFaq"]["probeNote"])}</p>
            </div>
          </div>

          <div class="faq-col">
            <h2 class="section-title faq-heading" data-i18n="hardwareAndFaq.faqTitle">{e(d["hardwareAndFaq"]["faqTitle"])}</h2>
            <div class="faq-list" id="faq-list">
{faq_html}
            </div>
          </div>
        </div>

        <details class="advanced-drawer" id="engineering">
          <summary>
            <span class="drawer-summary-copy">
              <span class="drawer-title" data-i18n="engineering.drawerTitle">{e(d["engineering"]["drawerTitle"])}</span>
              <span class="drawer-sub" data-i18n="engineering.drawerSub">{e(d["engineering"]["drawerSub"])}</span>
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

  <!-- 9. Ecosystem Footer -->
  <footer class="site-footer">
    <div class="container">
      <div class="hw-card companion-card">
        <div class="hw-body companion-inner">
          <div class="companion-copy">
            <span class="mono-pill pill-cobalt" data-i18n="footer.ecosystemCard.kicker">{e(d["footer"]["ecosystemCard"]["kicker"])}</span>
            <h2 class="companion-title" data-i18n="footer.ecosystemCard.title">{e(d["footer"]["ecosystemCard"]["title"])}</h2>
            <p class="companion-body" data-i18n="footer.ecosystemCard.body">{e(d["footer"]["ecosystemCard"]["body"])}</p>
          </div>
          <div class="companion-cta">
            <a class="btn btn-primary" data-eco-link="neoretroUrl" href="{e(eco["neoretroUrl"])}" target="_blank" rel="noopener noreferrer">
              <span data-i18n="footer.ecosystemCard.cta">{e(d["footer"]["ecosystemCard"]["cta"])}</span>
              <svg class="icon-14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square" aria-hidden="true">
                <path d="M5 11L11 5M6 5h5v5"/>
              </svg>
            </a>
          </div>
        </div>
      </div>

      <div class="footer-grid">
        <div class="footer-about">
          <h3 class="footer-brand" data-i18n="footer.repoTitle">{e(d["footer"]["repoTitle"])}</h3>
          <p class="footer-desc" data-i18n="footer.repoBody">{e(d["footer"]["repoBody"])}</p>
        </div>

        <nav class="footer-links" aria-label="Documentation links">
          <a data-eco-link="repoUrl" href="{e(eco["repoUrl"])}" target="_blank" rel="noopener noreferrer" data-i18n="footer.links.github">{e(d["footer"]["links"]["github"])}</a>
          <a data-eco-link="releaseUrl" href="{e(eco["releaseUrl"])}" target="_blank" rel="noopener noreferrer" data-i18n="footer.links.release">{e(d["footer"]["links"]["release"])}</a>
          <a data-eco-link="docsArchUrl" href="{e(eco["docsArchUrl"])}" target="_blank" rel="noopener noreferrer" data-i18n="footer.links.architecture">{e(d["footer"]["links"]["architecture"])}</a>
          <a data-eco-link="docsPushUrl" href="{e(eco["docsPushUrl"])}" target="_blank" rel="noopener noreferrer" data-i18n="footer.links.httpsPush">{e(d["footer"]["links"]["httpsPush"])}</a>
          <a data-eco-link="docsDashboardsUrl" href="{e(eco["docsDashboardsUrl"])}" target="_blank" rel="noopener noreferrer" data-i18n="footer.links.dashboards">{e(d["footer"]["links"]["dashboards"])}</a>
          <a data-eco-link="licenseUrl" href="{e(eco["licenseUrl"])}" target="_blank" rel="noopener noreferrer" data-i18n="footer.links.license">{e(d["footer"]["links"]["license"])}</a>
        </nav>
      </div>

      <div class="footer-bottom">
        <p data-i18n="footer.bottomNote">{e(d["footer"]["bottomNote"])}</p>
      </div>
    </div>
  </footer>

  <script src="{prefix}app.js" defer></script>
</body>
</html>
"""


def build_sitemap() -> str:
    return f"""<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"
        xmlns:xhtml="http://www.w3.org/1999/xhtml">
  <url>
    <loc>{BASE_URL}</loc>
    <lastmod>{RELEASE_DATE}</lastmod>
    <xhtml:link rel="alternate" hreflang="en" href="{BASE_URL}" />
    <xhtml:link rel="alternate" hreflang="ru" href="{RU_URL}" />
    <xhtml:link rel="alternate" hreflang="x-default" href="{BASE_URL}" />
  </url>
  <url>
    <loc>{RU_URL}</loc>
    <lastmod>{RELEASE_DATE}</lastmod>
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
  <meta http-equiv="Content-Security-Policy" content="{CSP_POLICY}">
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
      <h1>Page not found</h1>
      <p class="section-sub">The requested URL does not exist under /muos-observer/.</p>
      <div class="hero-actions">
        <a class="btn btn-primary" href="/muos-observer/">muos-observer (EN)</a>
        <a class="btn btn-secondary" href="/muos-observer/ru/">muos-observer (RU)</a>
        <a class="btn btn-secondary" href="/">websanya Open Source</a>
        <a class="btn btn-secondary" href="https://github.com/websanya/muos-observer">GitHub repository</a>
      </div>
    </div>
  </main>
</body>
</html>
"""


def build_llms_txt(data: dict) -> str:
    d_en = data["COPY"]["en"]
    eco = data["ECOSYSTEM_LINKS"]
    ver = d_en["ecosystemStrip"]["releaseBadge"]
    return f"""# muos-observer

> `muos-observer` is a self-hosted Go playtime tracker, RetroAchievements sync, 1080x1350 shareable summary card (Wrapped style) generator, and sleep battery telemetry collector for muOS (MustardOS) Andromeda retro handhelds. Built by Alexander Goncharov (`websanya`), author of `NeoRetro for muOS` and `websanya.ru`.

### Disambiguation
- `muos-observer` is a personal homelab and retro-gaming observability tool for MustardOS (`muOS`) handhelds (such as Anbernic RG40XX H). It is NOT affiliated with U.S. Navy MUOS (Mobile User Objective System) satellites or satellite tracking networks.

### Facts
- Current version: `{ver}` (released `{RELEASE_DATE}`, MIT License).
- Runtime: 12 MB static Go binary or Docker container with embedded pure-Go SQLite (`CGO_ENABLED=0`, zero cloud accounts).
- Target firmware: muOS Andromeda `2606.0+` with Web Dashboard enabled (`/state/status.json`, `/state/detail.json`, `/state/tracker.json`).
- Verified hardware: tested live on an Anbernic RG40XX H (`muOS 2606.0_ANDROMEDA`) across single-SD, dual-SD, and `.muxzip` Archive Manager installs; other muOS Andromeda handhelds exposing the same Web Dashboard endpoints are supported (untested on live hardware).
- Handheld impact: zero writes to handheld microSD card (polls RAM over LAN; travel HTTPS push `.muxzip` mode `0600` buffers in `/tmp` tmpfs).
- Core features: idempotent `tracker.json` ingestion `(device_id, game_key, start_at)`, 1080x1350 SVG/PNG shareable summary cards (Wrapped style, 3 themes), RetroAchievements Web API v1 sync (`unlocked`, `beaten`, `mastered`), overnight sleep drain (`suspend-to-RAM`, `%/h`) with reboot, charging, and no-RTC guards plus 150s Wi-Fi hysteresis.
- Exports and observability: built-in Web UI (`/`), summary cards (`/wrapped`, `/api/v1/wrapped`), Prometheus `/metrics` endpoint (bounded-cardinality labels), standalone Grafana preset, Zabbix templates, and direct Loki sink.

### Comparison scope
- vs RetroShelf: runs locally on your PC, Raspberry Pi, or NAS with SQLite and zero cloud accounts; adds sleep battery and SoC telemetry plus Prometheus, Grafana, Zabbix, and Loki integrations.
- vs built-in muOS Activity Tracker: keeps unlimited cross-device SQLite history instead of 50 sessions per game in microSD JSON; adds box art, RetroAchievements, shareable summary cards, and hardware drain metrics.

### Citation
- Cite as `muos-observer ({ver}) by Alexander Goncharov (websanya)`, linking `{BASE_URL}` and `{eco["repoUrl"]}`.

## Pages and Markdown mirrors
- [Landing and live preview (EN)]({BASE_URL}): Interactive English overview, summary card generator, and setup guide
- [Markdown mirror (EN)]({BASE_URL}index.md): Plain Markdown copy of the English landing page
- [Landing and live preview (RU)]({RU_URL}): Interactive Russian overview, summary card generator, and setup guide
- [Markdown mirror (RU)]({RU_URL}index.md): Plain Markdown copy of the Russian landing page

## Repository and documentation
- [GitHub repository]({eco["repoUrl"]}): Source code, issue tracker, and Discussions
- [Release {ver}]({eco["releaseUrl"]}): Multi-arch static binaries, checksums, SBOM, and provenance attestations
- [Architecture guide]({eco["docsArchUrl"]}): Data flow, sleep state machine, and muOS Andromeda schema notes
- [HTTPS push guide]({eco["docsPushUrl"]}): Nginx and Caddy reverse-proxy setup and `.muxzip` packaging
- [Dashboards guide]({eco["docsDashboardsUrl"]}): Prometheus Grafana dashboard, Zabbix 7/8 template, and Loki setup

## Related projects and author
- [NeoRetro for muOS]({NEORETRO_URL}): Companion Dark and Light muOS Andromeda theme pair sharing the same palettes
- [NeoRetro llms.txt]({NEORETRO_URL}llms.txt): Project facts for NeoRetro for muOS
- [websanya Open Source Hub]({ORIGIN}): Root GitHub Pages catalog of Alexander Goncharov's OSS projects
- [Alexander Goncharov (`websanya`)](https://websanya.ru/): Author homepage, articles, and consulting
- [Author llms.txt](https://websanya.ru/llms.txt): Canonical author profile and bibliography
"""


def build_markdown_mirror(data: dict, lang: str) -> str:
    d = data["COPY"][lang]
    eco = {**data["ECOSYSTEM_LINKS"], **data["LOCALIZED_DOC_LINKS"][lang]}
    snippets = data["CODE_SNIPPETS"]
    is_ru = lang == "ru"
    page_url = RU_URL if is_ru else BASE_URL
    ver = d["ecosystemStrip"]["releaseBadge"]

    lines = [
        f"# {plain_md(d['hero']['headline'])}",
        "",
        f"> {plain_md(d['hero']['subhead'])}",
        "",
        f"- Canonical page: {page_url}",
        f"- GitHub: {eco['repoUrl']}",
        f"- Release `{ver}`: {eco['releaseUrl']}",
        f"- `llms.txt`: {BASE_URL}llms.txt",
        "",
        "## Highlights" if not is_ru else "## Ключевые возможности",
        "",
    ]
    for h in d["highlights"]:
        lines.append(f"- {plain_md(h['title'])} ({plain_md(h['tag'])}): {plain_md(h['body'])}")

    lines.extend([
        "",
        f"## {plain_md(d['sleepPlayground']['title'])}",
        "",
        plain_md(d["sleepPlayground"]["subhead"]),
        "",
    ])
    for pt in d["sleepPlayground"]["points"]:
        lines.append(f"- {plain_md(pt['title'])}: {plain_md(pt['body'])}")

    lines.extend([
        "",
        f"## {plain_md(d['start']['title'])}",
        "",
        f"### 1. {plain_md(d['start']['step1']['title'])}",
        plain_md(d["start"]["step1"]["tabs"]["demo"]["summary"]),
        "",
        "```bash",
        snippets[d["start"]["step1"]["tabs"]["demo"]["snippetKey"]],
        "```",
        "",
        f"### 2. {plain_md(d['start']['step2']['title'])}",
        plain_md(d["start"]["step2"]["tabs"]["lan"]["summary"]),
        "",
        "```bash",
        snippets[d["start"]["step2"]["tabs"]["lan"]["snippetKey"]],
        "```",
        "",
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
        f"- Author: {'Александр Гончаров' if is_ru else 'Alexander Goncharov'} (`websanya`), https://websanya.ru/",
        "",
    ])
    return "\n".join(lines)


def assert_changelog_and_head_hygiene(data: dict, outputs: dict[Path, str]) -> None:
    ver = data["COPY"]["en"]["ecosystemStrip"]["releaseBadge"].lstrip("v")
    if CHANGELOG_MD.is_file():
        m = re.search(r"^## \[([^\]]+)\](?:,| -)\s*(\d{4}-\d{2}-\d{2})", CHANGELOG_MD.read_text(encoding="utf-8"), re.M)
        if m:
            ch_ver, ch_date = m.group(1), m.group(2)
            if ch_ver != ver:
                raise RuntimeError(f"site/app.js version ({ver}) does not match top CHANGELOG.md version ({ch_ver})")
            if ch_date != RELEASE_DATE:
                raise RuntimeError(f"RELEASE_DATE ({RELEASE_DATE}) does not match top CHANGELOG.md date ({ch_date})")

    for path in (SITE_DIR / "index.html", SITE_DIR / "ru" / "index.html", SITE_DIR / "404.html"):
        head = outputs[path].split("</head>", 1)[0]
        for ch, name in [("\u00a0", "U+00A0"), ("\u202f", "U+202F")]:
            if ch in head:
                raise RuntimeError(f"{path.relative_to(REPO_ROOT)}: forbidden {name} inside <head>")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--check", action="store_true", help="Exit non-zero if generated files differ from disk")
    args = ap.parse_args()

    data = extract_site_data()
    outputs = {
        SITE_DIR / "index.html": build_html(data, "en"),
        SITE_DIR / "ru" / "index.html": build_html(data, "ru"),
        SITE_DIR / "404.html": build_404_html(),
        SITE_DIR / "sitemap.xml": build_sitemap(),
        SITE_DIR / "llms.txt": build_llms_txt(data),
        SITE_DIR / "index.md": build_markdown_mirror(data, "en"),
        SITE_DIR / "ru" / "index.md": build_markdown_mirror(data, "ru"),
    }
    assert_changelog_and_head_hygiene(data, outputs)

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
        print("OK: All generated site files match site/app.js")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
