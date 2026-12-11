// error: 'render()' is unavailable: a Page's markup is page.document.render()
import CiderSite

let html = Page(lang: "en", title: "Store", children: []).render()
