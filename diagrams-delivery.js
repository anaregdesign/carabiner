// Flint sign-in and the delivery examples in Flint and Whistle.
Object.assign(lessonDiagrams, {
  passkeys([device,sign,verify,challenge,response]) {
    return `<div class="passkey-pair">
      <div class="dg-node">${glyph("flint")}<strong>Flint</strong>${verify}</div>
      <div class="passkey-messages">
        <span>${challenge}</span>
        <span>${response}</span>
      </div>
      <div class="dg-node dg-focus">
        <svg class="glyph" viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round">
          <path d="M3 12a9 9 0 1 1 18 0v2m-18 1-.5 2M5 20c1-3 1-5 1-8a6 6 0 0 1 12 0q0 4 2 6m-12 3q1-3 1-9a3 3 0 0 1 6 0q0 5 2.5 9M12 12q0 7 2 10"/>
        </svg>
        <strong>${device}</strong>${sign}
      </div>
    </div>`;
  },

  oidc([authentication,token,authorization,read,save,allowed,denied]) {
    return `<div class="oidc-decision">
      <div class="dg-node">
        <strong>${glyph("flint")}${authentication}</strong>
        <div class="oidc-token">${token} <code>iss + sub</code></div>
      </div>
      ${glyph("arrow")}
      <div class="dg-node">
        <strong>${glyph("app")}${authorization}</strong>
        <div class="oidc-rule">${read}<b><span aria-hidden="true">✓</span> ${allowed}</b></div>
        <div class="oidc-rule">${save}<b><span aria-hidden="true">×</span> ${denied}</b></div>
      </div>
    </div>`;
  },

  outbox([apply,signup,task,stop,find,send]) {
    return `<div class="outbox-write dg-node dg-focus">
      <strong>Flashlight · ${apply}</strong>
      <div>${signup}</div><b>+</b><div>${task}</div>
    </div>
    <div class="outbox-stop">${stop}</div>
    <div class="outbox-resume dg-node">
      <strong>Whistle</strong><strong>Flint Worker</strong>
      <code>Tick ${glyph("arrow")}</code><span>${find}</span>
      <code>Push ${glyph("arrow")}</code><span>${send}</span>
    </div>`;
  },

  fanout([publish,done,noRetry,failed,retry]) {
    return `<div class="delivery-tree">
      <div class="dg-node delivery-topic">${glyph("whistle")}<strong>Topic · <code>jobs</code></strong>${publish}</div>
      <div class="delivery-branches" aria-hidden="true"></div>
      <div class="delivery-pair">
        <div class="dg-node"><small>Subscription</small><code>mail</code>${done}<b><span aria-hidden="true">✓</span> ${noRetry}</b></div>
        <div class="dg-node dg-focus"><small>Subscription</small><code>audit</code>${failed}<b><span aria-hidden="true">↻</span> ${retry}</b></div>
      </div>
    </div>`;
  },

  redelivery([first,lost,retry,exists,saved]) {
    return `<div class="delivery-tree">
      <div class="delivery-pair">
        <div class="dg-node"><strong>${first}</strong><code>P42</code>${lost}</div>
        <div class="dg-node"><strong>${retry}</strong><code>P42</code>${exists}</div>
      </div>
      <div class="delivery-branches" aria-hidden="true"></div>
      <div class="delivery-log dg-node dg-focus">
        <strong>${saved}</strong>
        <span><small>publication_id</small><code>P42</code></span>
        <span><small>Subscription</small><code>audit</code></span>
      </div>
    </div>`;
  },

  tick([scheduled,urgent,eligible,check]) {
    return `<div class="delivery-clock dg-node">
      <strong>NotBefore <code>09:00</code></strong>
      <div class="delivery-times">
        <div><time>08:50</time>${scheduled}</div>
        <div><time>08:55</time>${urgent}</div>
        <div><time>09:00</time>${eligible}</div>
      </div>
      <strong>Tick <code>tick_interval = 1m</code></strong>
      <div class="delivery-ticks" aria-hidden="true">${"<i></i>".repeat(11)}</div>
      ${check}
    </div>`;
  }
});
