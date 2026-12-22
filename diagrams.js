"use strict";

// The first string in each locale is the takeaway. The remaining labels belong
// to the article's renderer. Keep text in the DOM as the drawing reflows.
function lessonDiagram(item, locale) {
  const [caption,...labels]=item.diagram[locale];
  return `<figure class="lesson-diagram" data-lesson="${item.id}">
    <div class="sketch">${lessonDiagrams[item.id](labels)}</div>
    <figcaption>${caption}</figcaption>
  </figure>`;
}

// Two observations of the same change, aligned in time.
function changeTimeline(headers, rows) {
  return `<table class="change-timeline">
    <thead><tr>${headers.map(h=>`<th scope="col">${h}</th>`).join("")}</tr></thead>
    <tbody>${rows.map(([event,left,right])=>`<tr>
      <th scope="row">${event}</th><td>${left}</td><td>${right}</td>
    </tr>`).join("")}</tbody>
  </table>`;
}

const lessonDiagrams = {
  compute([maintenance,delivery,used,free]) {
    return `<div class="pool-tasks">
      ${[["searchlight",maintenance],["whistle",delivery]].map(([id,job])=>`
        <div class="dg-node"><strong>${glyph(id)}${nameOf(id)}</strong>${job}</div>`).join("")}
    </div>
    <div class="pool-slots dg-node">
      <strong>Camp worker pool · 8</strong>
      <div class="slot-groups">${[[6,used],[2,free]].map(([count,label])=>`
        <div><div class="slot-strip" aria-hidden="true">${"<i></i>".repeat(count)}</div>
          <b>${label} ${count}</b>
        </div>`).join("")}
      </div>
    </div>`;
  },

  keyspaces([index,documents,messages,cluster]) {
    return `<div class="ns-input dg-node">Namespace <code>shop</code></div>
    <div class="ns-branches">${hosted.map((id,i)=>`
      <div class="ns-lane">
        <strong data-color="${id}">${glyph(id)}${nameOf(id)}</strong>
        ${glyph("down")}
        <div class="ns-key"><code>${id}<b>.shop</b></code><small>${[index,documents,messages][i]}</small></div>
      </div>`).join("")}
    </div>
    <div class="ns-base">${glyph("hitch")}${cluster}</div>`;
  },

  "full-text"([title,body,either,both,phrase,match,miss]) {
    return `<div class="term-match">
      <div class="term-document">
        <strong>${glyph("search")}東京駅 Go</strong>
        <div class="dg-node">${title}<mark>東京駅</mark></div>
        <div class="dg-node">${body}<mark>GO</mark></div>
      </div>
      <div class="dg-node">${[["ANY",either],["ALL",both],["PHRASE",phrase]].map(([mode,rule])=>`
        <div class="match-rule"><code>${mode}</code><span>${rule}</span>
          <b>${mode==="PHRASE"?`× ${miss}`:`✓ ${match}`}</b></div>`).join("")}
      </div>
    </div>`;
  },

  "search-sync"([action,original,copy,late,deleted,visible,rejected]) {
    const gone=`<code>v9</code> ${deleted}`;
    return changeTimeline([action,"Flashlight","Searchlight"],[
      [`${original} <code>v9</code>`,deleted,`<b class="lagging"><code>v8</code> ${visible}</b>`],
      [copy,deleted,gone],
      [`${late} <code>v8</code>`,deleted,`${gone}<small>v8 &lt; v9 <span>${rejected}</span></small>`]
    ]);
  },

  wire([stored,mask,returned]) {
    const status='<code class="dg-focus">status = open</code>';
    return `<div class="mask-filter">
      <div class="dg-node"><strong>${stored}</strong><small>tickets / 001</small>
        ${status}<code>description = …</code>
      </div>
      <div class="mask-field">${mask}<code>status</code>${glyph("arrow")}</div>
      <div class="dg-node"><strong>Get · ${returned}</strong>${status}</div>
    </div>`;
  },

  apply([expected,stored,reject]) {
    return `<div class="write-test">
      <strong>tickets / 001 · <code>update_time</code></strong>
      <div class="dg-node">${expected}<code>09:00</code></div>
      <b>≠</b>
      <div class="dg-node">${stored}<code>09:03</code></div>
      <strong>${glyph("close")}${reject} <code>ABORTED</code></strong>
    </div>`;
  },

  projections([when,before,justAfter,caughtUp]) {
    const count=n=>`<b class="count-dots">${n}<span aria-hidden="true">${"<i></i>".repeat(n)}</span></b>`;
    return changeTimeline([when,"Get <code>001</code>","Count <code>open</code>"],[
      [before,"open",count(2)],
      [justAfter,"<strong>closed</strong>",`<span class="lagging">${count(2)}</span>`],
      [caughtUp,"closed",count(1)]
    ]);
  },

  database([changed,unchanged]) {
    return `<div class="ns-pair">${["alpha","beta"].map((ns,i)=>`
      <div class="dg-node">
        <strong>Namespace <code>${ns}</code></strong>
        <div class="document-path">Collection <code>tickets</code>
          <div class="dg-node ${i?"":"dg-focus"}">ID <code>001</code><b>${i?unchanged:changed}</b></div>
        </div>
        <small>Keyspace <code>flashlight.${ns}</code></small>
      </div>`).join("")}
    </div>`;
  }
};
