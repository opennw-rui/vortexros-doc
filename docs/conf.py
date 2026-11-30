import json
import re
from pathlib import Path

from pygments.lexers.special import TextLexer
from sphinx.search.zh import SearchChinese


class ChineseManualSearch(SearchChinese):
    # Use the same character-pair rule in the index and query. Keep existing
    # Jieba words and English stemming, including words absent from its dictionary.
    js_splitter_code = (Path(__file__).parent / "_static/search-query.js").read_text(encoding="utf-8")

    def split(self, text):
        words = super().split(text)
        for phrase in re.findall(r"[\u3400-\u9fff]+", text):
            words.extend(phrase[i:i + 2] for i in range(len(phrase) - 1))
        return words

project = "VortexROS 用户手册"
release = "v0.1.0-dev"
language = "zh_CN"
root_doc = "index"
extensions = ["myst_parser", "sphinx_rtd_theme"]
exclude_patterns = ["**/README.md"]
templates_path = ["_templates"]

html_theme = "sphinx_rtd_theme"
html_title = "VortexROS 用户手册"
html_baseurl = "https://opennw-rui.github.io/vortexros-doc/"
html_static_path = ["_static"]
html_css_files = ["manual.css"]
html_show_sourcelink = False
html_copy_source = False


def feature_navigation(app, page, template, context, doctree):
    env = app.env

    def entry(doc):
        metadata = env.metadata.get(doc, {})
        children = [entry(child) for child in env.toctree_includes.get(doc, [])]
        feature = bool(metadata.get("nav_feature"))
        return {
            "doc": doc,
            "title": metadata.get("nav_title") or env.titles[doc].astext(),
            "overview": metadata.get("nav_overview", "概览"),
            "active": doc == page or any(child["active"] for child in children),
            "children": [] if feature else children,
            "feature": feature,
        }

    context["feature_navigation"] = [
        entry(doc) for doc in env.toctree_includes[app.config.root_doc]
    ]


def section_redirects(app):
    manifest = Path(app.confdir) / "_templates" / "section-redirects.json"
    for old, (page, section) in json.loads(manifest.read_text(encoding="utf-8")).items():
        target = app.builder.get_relative_uri(old, page)
        yield old, {"target": target, "section": section}, "section-redirect.html"


def setup(app):
    app.add_search_language(ChineseManualSearch)
    app.add_lexer("vortexros-cli", TextLexer)
    app.add_lexer("vortexros-config", TextLexer)
    app.connect("html-page-context", feature_navigation)
    app.connect("html-collect-pages", section_redirects)
