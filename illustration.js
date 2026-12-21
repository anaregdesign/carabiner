// All objects share a 2:1 isometric grid. Use the same symbols on project pages.
function artwork() {
  const ramp=(id,...stops)=>`<linearGradient id="${id}">${stops.map((color,i)=>
    `<stop offset="${i/(stops.length-1)}" stop-color="${color}"/>`).join("")}</linearGradient>`;
  const tile="M-90-6 -12-45Q0-51 12-45L90-6Q102 0 90 6L12 45Q0 51-12 45L-90 6Q-102 0-90-6Z";
  const side="M-96 0Q-96 3-90 6L-12 45Q0 51 12 45L90 6Q96 3 96 0";
  const disk=(y)=>`<g transform="translate(0 ${y})">
    <path d="M-53 0v21a53 23 0 0 0 106 0V0" fill="url(#gold)"/>
    <ellipse rx="53" ry="23" fill="#fff1b5"/>
    <path d="M-51 6a53 23 0 0 0 102 0" fill="none" stroke="#fff" opacity=".6"/>
    <path d="M-31 25q9 4 19 4.5" fill="none" stroke="#be7212" stroke-width="4" stroke-linecap="round"/>
    <circle cx="29" cy="26" r="3" fill="#fff"/>
    </g>`;
  const cube=(x,y)=>`<g transform="translate(${x} ${y})" stroke-linejoin="round">
    <path d="M-22 0v-30L0-41 22-30v30L0 11Z" fill="url(#lilac)"/>
    <path d="M-22-30 0-19 22-30 0-41Z" fill="#c6baff" stroke="#e2dbff"/>
    <path d="M-22-30 0-19V11L-22 0" fill="#a98bff"/>
    <path d="M-16-19l9 4" stroke="#fff" stroke-width="3" stroke-linecap="round"/>
    </g>`;
  const layer=(y,i)=>`<g transform="translate(0 ${y})">
    <path d="${side}V21Q96 24 90 27L12 66Q0 72-12 66L-90 27Q-96 24-96 21Z" fill="url(#azure)"/>
    <path d="${tile}" fill="url(#sky)" stroke="#83ceff" stroke-width="1.4"/>
    <path d="${side}" fill="none" stroke="#bce5ff" stroke-width="1.8"/>
    ${i===2?'<path d="M-55 0 0-27.5 55 0 0 27.5Z" fill="white"/><path d="M-24 0 0-12 24 0 0 12Z" fill="#367afd"/>':''}
    <path d="M-77 19l15 7.5m6 3 5 2.5" stroke="white" stroke-width="3.2" stroke-linecap="round"/>
    ${[49,58,67,76].map(x=>`<ellipse cx="${x}" cy="${61-x/2}" rx="2.4" ry="3" fill="${x<60?"#74faff":"#0c2a90"}"/>`).join("")}
    </g>`;
  return `<svg class="symbols" aria-hidden="true" width="0" height="0" xmlns="http://www.w3.org/2000/svg"><defs>
    ${ramp("ceramic","#c9daf7","#e2edff","#aac2e9","#c8d9f7")}
    ${ramp("sky","#2d77fc","#67baff","#397bfe")}
    ${ramp("azure","#2c72fe","#1353e8","#376fff","#123fb9","#102d9b","#2152da")}
    ${ramp("gold","#ffb825","#ffde67","#ffbf2d","#ed8b16","#ffb13a")}
    ${ramp("lilac","#9674ff","#734ee7","#693ad4")}
    ${ramp("mint","#48e0c5","#059b8b")}
    ${ramp("coral","#ff865d","#ffad7c","#ff6939","#de4117")}
    ${ramp("silver","#7f95bc","#f4faff","#99b8e3","#627fae","#c4d1ec")}
    <filter id="blur" x="-50%" y="-100%" width="200%" height="300%"><feGaussianBlur stdDeviation="8"/></filter>
    <g id="base">
      <path d="${tile}" transform="translate(0 23)" fill="#36599d" opacity=".21" filter="url(#blur)"/>
      <path d="${side}V12Q96 15 90 18L12 57Q0 63-12 57L-90 18Q-96 15-96 12Z" fill="url(#ceramic)" stroke="#abc5ec"/>
      <path d="${tile}" fill="#fff" stroke="#bfd2f1"/>
      <path d="${side}" fill="none" stroke="#fff" stroke-width="2"/>
      <ellipse rx="55" ry="18" fill="#3b5eaa" opacity=".23" filter="url(#blur)"/>
    </g>
    <g id="object-carabiner" transform="translate(0 -42) rotate(34)" stroke-linejoin="round" stroke-linecap="round" fill="none">
      <path id="clip" d="M42-14v-12a47 45 0 0 0-94 0l22 72a36 34 0 0 0 71-8v-6"/>
      <use href="#clip" stroke="#082e8e" stroke-width="23" transform="translate(5 5)"/>
      <use href="#clip" stroke="url(#azure)" stroke-width="21"/>
      <use href="#clip" stroke="url(#sky)" stroke-width="11" transform="translate(-2 -3)"/>
      <use href="#clip" stroke="#a3dfff" stroke-width="3.5" transform="translate(-4 -5)"/>
      <path d="M42-15V30" stroke="#5075ae" stroke-width="19"/>
      <path d="M42-15V30" stroke="url(#silver)" stroke-width="16" transform="rotate(1 42 0)"/>
      <rect x="26" y="-6" width="31" height="29" rx="5" fill="url(#mint)" stroke="#079485"/>
      <path d="M28 0h27m-27 7h27m-27 7h27" stroke="#83fbec" stroke-width="2"/>
    </g>
    <g id="object-searchlight" transform="translate(-7 -38) skewY(12)" stroke-linecap="round">
      <path d="M29 18 65 54" stroke="#093261" stroke-width="24"/>
      <path d="M29 16 65 52" stroke="#185998" stroke-width="21"/>
      <path d="M34 14 67 47" stroke="#468cc5" stroke-width="5"/>
      <circle cy="-11" r="48" fill="#9ce9ff" stroke="#046791" stroke-width="16" transform="translate(6 2)"/>
      <circle cy="-11" r="48" fill="#dcf8ff" stroke="#12aac8" stroke-width="13"/>
      <path d="M-47-22a48 48 0 0 1 89-13" fill="none" stroke="#84eff8" stroke-width="5"/>
      <path d="M-21-26h42m-42 15h42M-21 4H5" stroke="#076c9f" stroke-width="6"/>
    </g>
    <g id="object-flashlight">${[0,-33,-66].map(layer).join("")}</g>
    <g id="object-tarp" transform="translate(0 -16)">
      ${[0,-29,-58].map(disk).join("")}
      <ellipse cy="-74" rx="53" ry="23" fill="#ffda69" stroke="#fff4bc" stroke-width="1.6"/>
      <ellipse cy="-74" rx="41" ry="16" fill="#ffe797" stroke="#efad32" stroke-width="1.5"/>
      <ellipse cy="-74" rx="14" ry="6.5" fill="#e99d29" stroke="#fff7de" stroke-width="3"/>
    </g>
    <g id="rack">
      ${[14,0].map(y=>`<g transform="translate(1 ${y})">
        <rect width="34" height="13" rx="3.5" fill="url(#azure)"/>
        <rect width="34" height="10.5" rx="3" fill="url(#sky)"/>
        <path d="M5 5.5h9" stroke="white" stroke-width="2" stroke-linecap="round"/>
        <circle cx="25" cy="5.5" r="1.6" fill="#153cb6"/>
        <circle cx="30" cy="5.5" r="1.6" fill="#abffe1"/>
      </g>`).join("")}
    </g>
    <g id="server" stroke-linejoin="round">
      <path d="M4 33 53 8l49 25v19L53 77 4 52Z" fill="url(#lilac)"/>
      <path d="M4 33 53 58v19L4 52Z" fill="#8660df"/>
      <path d="M4 33 53 8l49 25-49 25Z" fill="#cbbdff" stroke="#e1d7ff"/>
      <path d="m11 45 14 7" stroke="#f7f5ff" stroke-width="3.5" stroke-linecap="round"/>
      <path d="m65 57 29-15m-29 20 29-15" stroke="#4720ad" stroke-width="2"/>
      <circle cx="39" cy="59" r="2.5" fill="#a2ffda"/>
      <circle cx="45" cy="62" r="2.5" fill="#a2ffda"/>
      <g transform="translate(53 29) scale(.48)">
        ${disk(0)}${disk(-29)}
        <ellipse cy="-29" rx="35" ry="13" fill="#ffe797" stroke="#efad32" stroke-width="3"/>
        <ellipse cy="-29" rx="13" ry="6" fill="#e99d29" stroke="#fff" stroke-width="3"/>
      </g>
    </g>
    <g id="object-hitch">
      <path d="M-41-9V-36L0-56 41-36V-9L0 12Z" fill="none" stroke="#8058e8" stroke-width="5"/>
      ${cube(0,-44)}${cube(-42,-9)}${cube(42,-9)}${cube(0,13)}
    </g>
    <g id="object-flint">
      <g transform="translate(-7 -34) skewY(22)">
        <path d="M-23-32V-56a23 26 0 1 1 46 0v24" fill="none" stroke="#57739e" stroke-width="15"/>
        <path d="M-23-32V-56a23 26 0 1 1 46 0v24" fill="none" stroke="url(#silver)" stroke-width="13"/>
        <path d="M-21-32V-55a21 24 0 0 1 42 0v23" fill="none" stroke="#fff" stroke-width="2" opacity=".7"/>
      </g>
      <path d="M-51-59Q-51-64-46-66L-28-75Q-24-77-19-75L46-43Q51-41 51-35V7Q51 13 46 15L28 24Q23 27 17 24L-46-7Q-51-9-51-15Z" fill="url(#coral)"/>
      <path d="M-51-59Q-51-66-44-63L19-32Q26-29 26-22V20Q26 27 19 24L-45-7Q-51-10-51-16Z" fill="#ff8052"/>
      <path d="M-49-64-28-75Q-24-77-19-75L46-43Q49-42 49-40L24-28Q23-30 19-32L-44-63Z" fill="#ffc4a2"/>
      <path d="M-47-64 19-32Q26-29 26-22V20" fill="none" stroke="#ffb597" stroke-width="2"/>
      <path d="M-13-35a10 12 0 0 0-5 21l-2 11 14 7-2-14Q4-20-13-35Z" fill="#a33523"/>
    </g>
    <g id="object-whistle" stroke-linejoin="round">
      <path d="M-72-55 67-109 20-8-9-22-32-4-41-39Z" fill="#078e85"/>
      <path d="M-72-55 67-109-41-39Z" fill="#62e3ca" stroke="#88f5e4"/>
      <path d="M-41-39 67-109-22-30-32-4Z" fill="#0baf9c"/>
      <path d="M-22-30 67-109 20-8Z" fill="url(#mint)" stroke="#55ebca"/>
      <path d="M-41-39 67-109-22-30 20-8" fill="none" stroke="#befff1" stroke-width="1.5"/>
      <path d="M-65-25l-20 13m20 6-12 8m22 2-17 12" stroke="#41cbb3" stroke-width="3" stroke-linecap="round"/>
    </g>
  </defs></svg>`;
}

function objectArt(id) {
  return `<svg class="object" viewBox="-108 -125 216 205" aria-hidden="true">
    <use href="#base" transform="translate(0 12)"/>
    <use href="#object-${id}" transform="scale(${id==="flashlight"?.8:.98})"/>
  </svg>`;
}
