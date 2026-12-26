"""Basic structural and local link checks for a standalone dao1c milestone."""
from html.parser import HTMLParser
from pathlib import Path
from sys import argv
from urllib.parse import unquote, urlsplit


class Report(HTMLParser):
    def __init__(self):
        super().__init__()
        self.stack = []
        self.ids = set()
        self.links = []
        self.tags = []

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        self.tags.append(tag)
        if tag not in 'area base br col embed hr img input link meta param source track wbr'.split():
            self.stack.append(tag)
        if 'id' in attrs:
            key = attrs['id']
            if not key or key in self.ids:
                raise ValueError(f'Invalid or duplicate id: {key}')
            self.ids.add(key)
        if tag == 'a':
            self.links.append(attrs['href'])

    def handle_endtag(self, tag):
        if not self.stack or self.stack.pop() != tag:
            raise ValueError(f'Unexpected </{tag}> at {self.getpos()}')


path = Path(argv[1])
report = Report()
report.feed(path.read_text(encoding='utf-8'))
report.close()
if report.stack or report.tags.count('h1') != 1:
    raise ValueError(f'Check h1 and unclosed tags: {report.stack}')
for href in report.links:
    url = urlsplit(href)
    if url.scheme in ('http', 'https'):
        continue
    target = Path(unquote(url.path))
    if not href or url.scheme or url.netloc or target.is_absolute():
        raise ValueError(href)
    if url.path and not (path.parent / target).exists():
        raise FileNotFoundError(href)
    if not url.path and unquote(url.fragment) not in report.ids:
        raise ValueError(href)
print(f'OK: {len(report.links)} links, {len(report.ids)} ids (external URLs not fetched)')
