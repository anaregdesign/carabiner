# Carabiner guide

[Open the guide](https://anaregdesign.github.io/carabiner/) · [日本語](https://anaregdesign.github.io/carabiner/?lang=ja) · [English](https://anaregdesign.github.io/carabiner/?lang=en) · [Español](https://anaregdesign.github.io/carabiner/?lang=es) · [한국어](https://anaregdesign.github.io/carabiner/?lang=ko) · [简体中文](https://anaregdesign.github.io/carabiner/?lang=zh-Hans) · [繁體中文](https://anaregdesign.github.io/carabiner/?lang=zh-Hant)

Carabiner runs Searchlight, Flashlight and Whistle together. They share compute in one process and disk space across the Stores of a distributed Hitch cluster. Both the application and Flint use Carabiner. Flint authenticates users. The application decides what each user can do.

In the opening diagram, change the number of Carabiner replicas and Hitch Stores independently. Open the [scaling lab](https://anaregdesign.github.io/carabiner/?lab=overview&compute=2&storage=5#scale) to see how requests and stored data are distributed. The example keeps three copies per data range.

The guide starts with the architecture, then covers individual projects, [technical guides](https://anaregdesign.github.io/carabiner/?view=learn) and [interactive labs](https://anaregdesign.github.io/carabiner/?view=labs). For deployment and configuration, see the [server README](https://github.com/anaregdesign/carabiner/tree/main#readme).

## Edit the guide

GitHub Pages serves this branch directly from the root. The site uses plain HTML, CSS and JavaScript. Preview it from this directory with a static HTTP server.

```sh
python3 -m http.server 8000 --bind 127.0.0.1
```

Open [the local site](http://127.0.0.1:8000/). Check the architecture views, project links, search and labs at desktop and phone widths. Switch languages on an article and a lab. Check bookmarked URLs such as `?article=database` and `#scale` when changing routes.

* `index.html` sets script order. Keep lesson files after `guide.js` and before the project translations.
* `site.js`, `illustration.js` and `site.css` render the diagrams, navigation and articles.
* `projects*.js` supplies localized page copy. Each `learn-*.js` contributes lessons with stable IDs, six translations and a link to a specification.
* Each article has a renderer in `diagrams.js`, `diagrams-delivery.js` or `diagrams-storage.js` keyed by lesson ID. In each locale, put the caption first in the lesson’s `diagram` array, followed by the labels in the order the renderer takes them. Check the example with the longest labels at phone width.
* `lab.js` composes the four lab groups. The simulations run locally in the browser.

## Source

Adapted from the [Flashlight guide](https://github.com/anaregdesign/flashlight/tree/c1c959a2f39ac6e621a5bc7bbaab227114a91a6c) for [Carabiner issue 7](https://github.com/anaregdesign/carabiner/issues/7). See the [MIT license](LICENSE).
