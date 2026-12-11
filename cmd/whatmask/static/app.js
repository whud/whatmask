const input = document.getElementById('input');
const errorDiv = document.getElementById('error');
const resultsDiv = document.getElementById('results');
const ERROR_DELAY = 1000; // wait this long before showing an error while typing
let timer = null;
let errorTimer = null;
let latestRequest = 0; // only the newest request may update the page

input.addEventListener('input', function () {
  clearTimeout(timer);
  clearTimeout(errorTimer);
  errorDiv.textContent = '';
  const val = this.value.trim();
  if (!val) {
    latestRequest++; // ignore any answer still on its way
    resultsDiv.innerHTML = '';
    return;
  }
  timer = setTimeout(() => fetchCalc(val, false), 300);
});

// Enter calculates at once and shows any error without waiting.
input.addEventListener('keydown', function (e) {
  if (e.key !== 'Enter') return;
  const val = this.value.trim();
  if (!val) return;
  clearTimeout(timer);
  clearTimeout(errorTimer);
  fetchCalc(val, true);
});

function errorMessage(error) {
  if (error === 'invalid input') {
    return 'Not a valid mask or network. Try /24, 192.168.1.0/24 or 2001:db8::/32.';
  }
  return error.charAt(0).toUpperCase() + error.slice(1);
}

async function fetchCalc(val, immediate) {
  const request = ++latestRequest;
  let data;
  try {
    const res = await fetch('/api/calc?input=' + encodeURIComponent(val));
    data = await res.json();
  } catch {
    data = { error: 'could not reach the server' };
  }
  if (request !== latestRequest) return; // a newer request has been sent

  errorDiv.textContent = '';
  resultsDiv.innerHTML = '';
  if (data.error) {
    // While typing, the input is often incomplete: only show the error
    // if no further typing follows.
    const message = errorMessage(data.error);
    if (immediate) {
      errorDiv.textContent = message;
    } else {
      errorTimer = setTimeout(() => {
        if (request === latestRequest) errorDiv.textContent = message;
      }, ERROR_DELAY);
    }
    return;
  }
  renderResults(data);
}

function renderResults(data) {
  // Each row is [label, value] or [label, value, expanded form].
  const rows = [];

  if (data.mode === 'network6') {
    rows.push(
      ['Address', data.address, data.address_full],
      ['Prefix Length', '/' + data.cidr],
      ['Network', data.network, data.network_full],
      ['Last', data.last, data.last_full],
      ['Total Addresses', data.total],
      ['Type', data.type]
    );
  } else {
    if (data.mode === 'network') {
      rows.push(['IP Entered', data.address]);
    }
    rows.push(
      ['CIDR', '/' + data.cidr],
      ['Netmask', data.netmask],
      ['Netmask (hex)', data.hex],
      ['Wildcard Bits', data.wildcard]
    );
    if (data.mode === 'network') {
      rows.push(
        ['Network Address', data.network],
        ['Broadcast Address', data.broadcast],
        ['First Usable IP', data.first],
        ['Last Usable IP', data.last]
      );
    }
    rows.push(['Usable IPs', data.usable.toString()]);
  }

  const table = document.createElement('table');
  for (const [label, value, expanded] of rows) {
    const tr = document.createElement('tr');
    const th = document.createElement('th');
    th.scope = 'row';
    th.textContent = label;
    const td = document.createElement('td');
    td.appendChild(breakable(value));
    if (expanded) {
      const span = document.createElement('span');
      span.className = 'expanded';
      span.appendChild(breakable(expanded));
      td.appendChild(span);
    }
    tr.appendChild(th);
    tr.appendChild(td);
    table.appendChild(tr);
  }
  resultsDiv.appendChild(table);
}

// breakable returns text that may wrap after ':' and '.' when the line is
// too narrow. <wbr> marks a break point without changing the copied text.
function breakable(text) {
  const frag = document.createDocumentFragment();
  for (const part of text.split(/(?<=[:.])/)) {
    frag.append(part, document.createElement('wbr'));
  }
  frag.lastChild.remove();
  return frag;
}

// Show the running version next to the GitHub link in the footer.
// Release versions (v1.2.3) link to their release notes.
async function showVersion() {
  try {
    const res = await fetch('/api/version');
    const { version } = await res.json();
    if (!version) return;
    const span = document.getElementById('version');
    span.append(' \u00b7 ');
    if (/^v\d+\.\d+\.\d+$/.test(version)) {
      const a = document.createElement('a');
      a.href = 'https://github.com/whud/whatmask/releases/tag/' + version;
      a.textContent = version;
      span.append(a);
    } else {
      span.append(version);
    }
  } catch {
    // The version is only informational; leave the footer as it is.
  }
}

showVersion();

input.focus();
