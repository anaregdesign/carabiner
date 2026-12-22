Object.assign(lessonDiagrams, {
  mvcc([open, updated, latest, snapshot]) {
    const track=(label, end, fixed)=>`<tr>
      <th scope="row">${label}</th>
      ${["v1",end].map(v=>`<td><code class="dg-node ${fixed?"dg-focus":""}">${v}</code></td>`).join("")}
    </tr>`;
    return `<table class="version-tracks">
      <thead><tr><th scope="col">K1</th><th scope="col">${open}</th><th scope="col">${updated}</th></tr></thead>
      <tbody>${track(latest,"v2",false)}${track(snapshot,"v1",true)}</tbody>
    </table>`;
  },

  transaction([prepareA, prepareB, decision]) {
    return `<div class="shard-vote">
      <div class="dg-node">${prepareA}<code>K1 = 10</code></div>
      <div class="dg-node">${prepareB}<code>K2 = 20</code></div>
      <strong class="dg-node dg-focus">${decision}</strong>
    </div>`;
  },

  journal([applied, committed, pending, replay, restored]) {
    return `<div class="replay-log">
      <strong>Raft Journal</strong>
      <div class="log-strip">
        ${[applied,committed,pending].map((label,i)=>`<div class="dg-node ${i===1?"dg-focus":""}">
          <b>${100+i}</b><code>K1 = v${i+1}</code><small>${label}</small>
        </div>`).join("")}
      </div>
      <div class="replay-entry">${glyph("down")}<small>${replay}</small></div>
      <div class="dg-node">${restored} <code>K1 = v2</code></div>
    </div>`;
  },

  btree([query, ranges, leaves, address]) {
    const leaf=keys=>`<div class="dg-node">${keys.map(k=>`<code${k===2?' class="dg-focus"':""}>K${k}</code>`).join("")}</div>`;
    return `<div class="key-tree">
      <strong>${glyph("search")}${query}</strong>
      <small class="dg-note">${ranges}</small>
      <div class="tree-root dg-node"><code class="dg-focus">K1–K3</code><code>K4–K6</code></div>
      <svg viewBox="0 0 120 24" preserveAspectRatio="none" aria-hidden="true">
        <path d="M40 0 V12 H30 V24" stroke="currentColor"/>
        <path d="M80 0 V12 H90 V24" stroke="#a5b0c1"/>
      </svg>
      <small class="dg-note">${leaves}</small>
      <div class="tree-leaves">${leaf([1,2,3])}${leaf([4,5,6])}</div>
      <small class="dg-note">${address}</small>
      <div class="tree-address"><code class="dg-node dg-focus">F3 + 128 B</code></div>
    </div>`;
  },

  compaction([obsolete, copy, waiting, target]) {
    return `<div class="compact-files">
      <div class="dg-node">
        <strong>F1</strong><small>${waiting}</small>
        <div class="dg-note"><s>K1 · v1</s> ${obsolete}</div>
        <code>K2</code>
      </div>
      <div class="copy-record"><small>${copy}</small>${glyph("arrow")}</div>
      <div class="dg-node">
        <strong>F2</strong><small>${target}</small>
        <code class="dg-focus">K2</code>
      </div>
    </div>`;
  },

  lru([read, evicted, cache, oldest, latest]) {
    // Each line follows one cached key as its recency changes.
    const paths=(k1,k2)=>`<tr aria-hidden="true"><td></td><td colspan="3">
      <svg viewBox="0 0 300 24" preserveAspectRatio="none">
        <path d="${k2}" stroke="#8492aa"/>
        <path d="${k1}" stroke="currentColor"/>
      </svg></td></tr>`;
    const row=(key,out,older,newer)=>`<tr><th scope="row"><code>${key}</code></th>
      <td>${out?`<code class="dg-node">${out}</code>`:"—"}</td>
      ${[older,newer].map(k=>`<td><code class="dg-node ${k==="K1"?"dg-focus":""}">${k}</code></td>`).join("")}
    </tr>`;
    return `<table class="cache-tracks">
      <colgroup span="2"></colgroup><colgroup span="2"></colgroup>
      <thead>
        <tr><th scope="col" rowspan="2">${read}</th><th scope="col" rowspan="2">${evicted}</th>
          <th scope="colgroup" colspan="2">${cache}</th></tr>
        <tr><th scope="col">${oldest}</th><th scope="col">${latest}</th></tr>
      </thead>
      <tbody>
        ${row("K1, K2",null,"K1","K2")}
        ${paths("M150 0 L250 24","M250 0 L150 24")}
        ${row("K1",null,"K2","K1")}
        ${paths("M250 0 L150 24","M150 0 L50 24")}
        ${row("K3","K2","K1","K3")}
      </tbody>
    </table>`;
  }
});
