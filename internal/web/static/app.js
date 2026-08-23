async function fetchJSON(path) {
  const res = await fetch('/api' + path);
  if (!res.ok) throw new Error(res.statusText);
  return res.json();
}

function renderTelemetry(data) {
  const dl = document.getElementById('telemetry');
  dl.innerHTML = '';
  const fields = [
    ['Tank', data.tank], ['State', data.state], ['CO2 PSI', data.co2_psi],
    ['Hold Active', data.hold_active], ['Stage', data.stage], ['Target C', data.target_c]
  ];
  for (const [label, value] of fields) {
    const dt = document.createElement('dt');
    dt.textContent = label;
    const dd = document.createElement('dd');
    dd.textContent = value ?? '-';
    dl.appendChild(dt);
    dl.appendChild(dd);
  }
}

function renderAlarms(alarms) {
  const ul = document.getElementById('alarm-list');
  ul.innerHTML = '';
  if (!alarms || alarms.length === 0) {
    const li = document.createElement('li');
    li.textContent = 'No active alarms';
    ul.appendChild(li);
    return;
  }
  for (const a of alarms) {
    const li = document.createElement('li');
    li.textContent = a.Code + ': ' + a.Message;
    ul.appendChild(li);
  }
}

function renderZones(snap) {
  const tbody = document.querySelector('#zone-table tbody');
  tbody.innerHTML = '';
  for (const z of (snap.Zones || [])) {
    const tr = document.createElement('tr');
    tr.innerHTML = '<td>' + z.Zone + '</td><td>' + (z.LastFlow || z.Setpoint?.LitersPerMinute || '-') + '</td><td>' + (z.TargetC || '-') + '</td>';
    tbody.appendChild(tr);
  }
}

async function refresh() {
  try {
    const [tel, snap, alarms] = await Promise.all([
      fetchJSON('/telemetry'), fetchJSON('/snapshot'), fetchJSON('/alarms')
    ]);
    renderTelemetry(tel);
    renderZones(snap);
    renderAlarms(alarms);
  } catch (e) {
    console.error('refresh failed', e);
  }
}

refresh();
setInterval(refresh, 5000);