const ENDPOINTS = [
  {
    group: "Public & Health",
    items: [
      { method: "GET", path: "/", role: "Public", desc: "Info dasar API" },
      { method: "GET", path: "/api/health", role: "Public", desc: "Status database, goroutine, dan RAM" },
      { method: "GET", path: "/api/ujian/classes/all", role: "Public", desc: "Daftar semua kelas" }
    ]
  },
  {
    group: "Autentikasi",
    items: [
      {
        method: "POST", path: "/api/auth/login", role: "Public",
        desc: "Login dengan username & password untuk mendapatkan JWT",
        body: { username: "admin", password: "admin123" }
      },
      {
        method: "POST", path: "/api/auth/student-enter", role: "Public",
        desc: "Masuk cepat siswa menggunakan username atau NISN",
        body: { username: "siswa1" }
      },
      { method: "GET", path: "/api/auth/me", role: "Auth", desc: "Cek profil user dari JWT aktif" }
    ]
  },
  {
    group: "Bank Soal (ADMIN / GURU)",
    items: [
      { method: "GET", path: "/api/bank-soal", role: "ADMIN/GURU", desc: "Daftar seluruh bank soal" },
      {
        method: "POST", path: "/api/bank-soal", role: "ADMIN/GURU",
        desc: "Buat bank soal baru",
        body: { kode: "BS-TEST-01", judul: "Bank Soal Uji Coba", deskripsi: "Deskripsi", mapelId: "<MAPEL_ID>" }
      },
      {
        method: "PUT", path: "/api/bank-soal/{id}", role: "ADMIN/GURU",
        desc: "Update bank soal berdasarkan ID",
        body: { judul: "Bank Soal Diperbarui" }
      },
      { method: "DELETE", path: "/api/bank-soal/{id}", role: "ADMIN/GURU", desc: "Hapus bank soal" },
      { method: "GET", path: "/api/bank-soal/{id}/soal", role: "ADMIN/GURU", desc: "Daftar soal & pilihan jawaban" },
      {
        method: "POST", path: "/api/bank-soal/{id}/soal", role: "ADMIN/GURU",
        desc: "Tambah 1 soal pilihan ganda",
        body: {
          nomorUrut: 1, tipeSoal: "PILIHAN_GANDA", pertanyaan: "Ibu kota Indonesia adalah?",
          bobotNilai: 1,
          pilihanJawaban: [
            { label: "A", teks: "Jakarta", isKunci: true },
            { label: "B", teks: "Bandung", isKunci: false }
          ]
        }
      },
      {
        method: "POST", path: "/api/bank-soal/{id}/soal/import", role: "ADMIN/GURU",
        desc: "Import banyak soal sekaligus (array JSON)",
        body: [
          {
            nomorUrut: 2, tipeSoal: "PILIHAN_GANDA", pertanyaan: "2 + 2 = ?",
            pilihanJawaban: [
              { label: "A", teks: "4", isKunci: true },
              { label: "B", teks: "5", isKunci: false }
            ]
          }
        ]
      },
      {
        method: "PUT", path: "/api/bank-soal/soal/{soalId}", role: "ADMIN/GURU",
        desc: "Update soal berdasarkan soalId",
        body: { pertanyaan: "Pertanyaan diperbarui" }
      },
      { method: "DELETE", path: "/api/bank-soal/soal/{soalId}", role: "ADMIN/GURU", desc: "Hapus soal" }
    ]
  },
  {
    group: "Ujian & Kelas",
    items: [
      { method: "GET", path: "/api/ujian", role: "Auth", desc: "Daftar ujian (token disembunyikan untuk siswa)" },
      {
        method: "POST", path: "/api/ujian", role: "ADMIN/GURU",
        desc: "Buat paket ujian baru",
        body: {
          judul: "Ujian Harian 1", mapelId: "<MAPEL_ID>", bankSoalId: "<BANK_SOAL_ID>",
          durasiMenit: 60, kkm: 75, acakSoal: true, acakOpsi: true, tampilkanNilai: true, kelasIds: []
        }
      },
      { method: "PATCH", path: "/api/ujian/{id}/start", role: "ADMIN/GURU", desc: "Aktifkan ujian (AKTIF)" },
      { method: "PATCH", path: "/api/ujian/{id}/finish", role: "ADMIN/GURU", desc: "Selesaikan ujian (SELESAI)" },
      { method: "PATCH", path: "/api/ujian/{id}/token", role: "ADMIN/GURU", desc: "Generate token ujian baru" },
      {
        method: "PATCH", path: "/api/ujian/{id}/kkm", role: "ADMIN/GURU",
        desc: "Ubah nilai KKM ujian",
        body: { kkm: 80 }
      },
      { method: "DELETE", path: "/api/ujian/{id}", role: "ADMIN/GURU", desc: "Hapus ujian" },
      {
        method: "POST", path: "/api/ujian/classes", role: "ADMIN/GURU",
        desc: "Tambah kelas baru",
        body: { nama: "XII MIPA 3", tingkat: 12, jurusan: "MIPA" }
      }
    ]
  },
  {
    group: "Pelaksanaan Ujian (SISWA)",
    items: [
      {
        method: "POST", path: "/api/exam/start", role: "SISWA",
        desc: "Mulai/lanjut sesi ujian dan ambil soal tanpa isKunci",
        body: { ujianId: "<UJIAN_ID>", token: "PAN-2026" }
      },
      { method: "GET", path: "/api/exam/status", role: "SISWA", desc: "Cek status sesi ujian terakhir siswa" },
      { method: "GET", path: "/api/exam/status/{sesiId}", role: "SISWA", desc: "Cek status sesi tertentu" },
      {
        method: "PUT", path: "/api/exam/answer", role: "SISWA",
        desc: "Simpan 1 jawaban siswa",
        body: { sesiUjianId: "<SESI_ID>", soalId: "<SOAL_ID>", pilihanId: "<PILIHAN_ID>", isRaguRagu: false }
      },
      {
        method: "PUT", path: "/api/exam/answers/batch", role: "SISWA",
        desc: "Simpan banyak jawaban sekaligus dalam 1 transaksi",
        body: {
          sesiUjianId: "<SESI_ID>",
          answers: [{ soalId: "<SOAL_ID>", pilihanId: "<PILIHAN_ID>", isRaguRagu: false }]
        }
      },
      {
        method: "POST", path: "/api/exam/violation", role: "SISWA",
        desc: "Catat pelanggaran ujian",
        body: { sesiUjianId: "<SESI_ID>" }
      },
      {
        method: "POST", path: "/api/exam/submit", role: "SISWA",
        desc: "Submit ujian & hitung nilai akhir",
        body: { sesiUjianId: "<SESI_ID>" }
      }
    ]
  },
  {
    group: "Proctoring / Pengawas",
    items: [
      { method: "GET", path: "/api/proctoring/broadcast/active", role: "Auth", desc: "Ambil pengumuman aktif" },
      { method: "GET", path: "/api/proctoring", role: "ADMIN/GURU", desc: "Pantau semua sesi ujian" },
      { method: "GET", path: "/api/proctoring/{ujianId}", role: "ADMIN/GURU", desc: "Pantau sesi per ujian" },
      { method: "POST", path: "/api/proctoring/unlock", role: "ADMIN/GURU", desc: "Buka kunci sesi", body: { sesiUjianId: "<SESI_ID>" } },
      { method: "POST", path: "/api/proctoring/reset-login", role: "ADMIN/GURU", desc: "Reset IP/User-Agent sesi", body: { sesiUjianId: "<SESI_ID>" } },
      { method: "POST", path: "/api/proctoring/reset-answers", role: "ADMIN/GURU", desc: "Reset jawaban sesi", body: { sesiUjianId: "<SESI_ID>" } },
      { method: "POST", path: "/api/proctoring/add-time", role: "ADMIN/GURU", desc: "Tambah waktu siswa", body: { sesiUjianId: "<SESI_ID>", extraMenit: 10 } },
      { method: "POST", path: "/api/proctoring/warn", role: "ADMIN/GURU", desc: "Kirim peringatan ke siswa", body: { siswaId: "<SISWA_ID>", pesan: "Harap fokus!" } },
      { method: "POST", path: "/api/proctoring/broadcast", role: "ADMIN/GURU", desc: "Kirim broadcast ke semua peserta", body: { pesan: "Waktu tersisa 15 menit" } }
    ]
  },
  {
    group: "Nilai & Siswa (ADMIN / GURU)",
    items: [
      { method: "GET", path: "/api/nilai", role: "ADMIN/GURU", desc: "Rekap nilai semua ujian selesai" },
      { method: "GET", path: "/api/nilai/{ujianId}", role: "ADMIN/GURU", desc: "Rekap nilai per ujian" },
      { method: "GET", path: "/api/nilai/detail/{sesiId}", role: "ADMIN/GURU", desc: "Detail jawaban siswa per sesi" },
      { method: "GET", path: "/api/nilai/{ujianId}/analisis-soal/{soalId}", role: "ADMIN/GURU", desc: "Statistik jawaban per soal" },
      { method: "GET", path: "/api/siswa", role: "ADMIN/GURU", desc: "Daftar seluruh siswa" },
      {
        method: "POST", path: "/api/siswa/import", role: "ADMIN/GURU",
        desc: "Import banyak siswa sekaligus",
        body: [{ username: "siswa_baru", nama: "Siswa Baru", kelasId: "<KELAS_ID>" }]
      },
      { method: "DELETE", path: "/api/siswa/{id}", role: "ADMIN/GURU", desc: "Hapus akun siswa" }
    ]
  }
];

const state = {
  token: localStorage.getItem("cbt_jwt_token") || "",
  userInfo: JSON.parse(localStorage.getItem("cbt_user_info") || "null"),
  selectedTemplatePath: "/api/health"
};

const els = {
  presetUrl: document.getElementById("presetUrl"),
  baseUrl: document.getElementById("baseUrl"),
  btnSmokeTest: document.getElementById("btnSmokeTest"),
  loginUser: document.getElementById("loginUser"),
  loginPass: document.getElementById("loginPass"),
  btnLogin: document.getElementById("btnLogin"),
  btnClearToken: document.getElementById("btnClearToken"),
  tokenBadge: document.getElementById("tokenBadge"),
  searchEndpoint: document.getElementById("searchEndpoint"),
  endpointList: document.getElementById("endpointList"),
  reqMethodBadge: document.getElementById("reqMethodBadge"),
  reqPath: document.getElementById("reqPath"),
  reqDesc: document.getElementById("reqDesc"),
  pathParamsBox: document.getElementById("pathParamsBox"),
  reqBody: document.getElementById("reqBody"),
  btnSend: document.getElementById("btnSend"),
  resStatus: document.getElementById("resStatus"),
  resTime: document.getElementById("resTime"),
  resOutput: document.getElementById("resOutput"),
  smokeCard: document.getElementById("smokeCard"),
  smokeSummary: document.getElementById("smokeSummary"),
  smokeResults: document.getElementById("smokeResults")
};

function updateTokenUI() {
  if (state.token && state.userInfo) {
    els.tokenBadge.textContent = `${state.userInfo.username} (${state.userInfo.role})`;
    els.tokenBadge.className = "badge badge-ok";
  } else if (state.token) {
    els.tokenBadge.textContent = "Token tersimpan";
    els.tokenBadge.className = "badge badge-ok";
  } else {
    els.tokenBadge.textContent = "Belum login";
    els.tokenBadge.className = "badge badge-muted";
  }
}

function renderEndpoints(filter = "") {
  const q = filter.trim().toLowerCase();
  els.endpointList.innerHTML = "";

  ENDPOINTS.forEach((group) => {
    const filtered = group.items.filter(
      (item) =>
        item.path.toLowerCase().includes(q) ||
        item.method.toLowerCase().includes(q) ||
        item.desc.toLowerCase().includes(q)
    );
    if (filtered.length === 0) return;

    const groupEl = document.createElement("div");
    const titleEl = document.createElement("div");
    titleEl.className = "group-title";
    titleEl.textContent = group.group;
    groupEl.appendChild(titleEl);

    filtered.forEach((item) => {
      const btn = document.createElement("button");
      btn.className = "endpoint-item";
      btn.innerHTML = `
        <span class="method ${item.method}">${item.method}</span>
        <span class="endpoint-path">${item.path}</span>
        <span class="role-tag">${item.role}</span>
      `;
      btn.addEventListener("click", () => selectEndpoint(item, btn));
      groupEl.appendChild(btn);
    });

    els.endpointList.appendChild(groupEl);
  });
}

function selectEndpoint(item, btnEl) {
  document.querySelectorAll(".endpoint-item.active").forEach((el) => el.classList.remove("active"));
  if (btnEl) btnEl.classList.add("active");

  state.selectedTemplatePath = item.path;
  els.reqMethodBadge.textContent = item.method;
  els.reqMethodBadge.className = `method ${item.method}`;
  els.reqPath.value = item.path;
  els.reqDesc.textContent = `${item.desc} • Akses: ${item.role}`;
  els.reqBody.value = item.body ? JSON.stringify(item.body, null, 2) : "";

  const paramMatches = [...item.path.matchAll(/\{([^}]+)\}/g)].map((m) => m[1]);
  if (paramMatches.length > 0) {
    els.pathParamsBox.classList.remove("hidden");
    els.pathParamsBox.innerHTML = "";
    paramMatches.forEach((paramName) => {
      const wrap = document.createElement("div");
      wrap.className = "param-field";
      wrap.innerHTML = `<label>{${paramName}}</label><input type="text" data-param="${paramName}" placeholder="Isi ${paramName}" />`;
      const input = wrap.querySelector("input");
      input.addEventListener("input", () => syncPathFromParams());
      els.pathParamsBox.appendChild(wrap);
    });
  } else {
    els.pathParamsBox.classList.add("hidden");
    els.pathParamsBox.innerHTML = "";
  }
}

function syncPathFromParams() {
  let updated = state.selectedTemplatePath;
  els.pathParamsBox.querySelectorAll("input[data-param]").forEach((inp) => {
    const val = inp.value.trim();
    if (val) {
      updated = updated.replace(`{${inp.dataset.param}}`, encodeURIComponent(val));
    }
  });
  els.reqPath.value = updated;
}

async function callApi(method, path, bodyObj = null, useAuth = true) {
  const base = els.baseUrl.value.replace(/\/+$/, "");
  const cleanPath = path.startsWith("/") ? path : `/${path}`;
  const headers = { "Content-Type": "application/json" };
  if (useAuth && state.token) {
    headers["Authorization"] = `Bearer ${state.token}`;
  }

  const opts = { method, headers };
  if (bodyObj !== null && !["GET", "HEAD"].includes(method)) {
    opts.body = typeof bodyObj === "string" ? bodyObj : JSON.stringify(bodyObj);
  }

  const t0 = performance.now();
  const res = await fetch(`${base}${cleanPath}`, opts);
  const elapsed = Math.round(performance.now() - t0);
  const text = await res.text();
  let parsed = text;
  try {
    parsed = JSON.parse(text);
  } catch {
    // keep raw text
  }
  return { status: res.status, ok: res.ok, elapsed, data: parsed };
}

els.btnSend.addEventListener("click", async () => {
  const method = els.reqMethodBadge.textContent;
  const path = els.reqPath.value.trim();
  const rawBody = els.reqBody.value.trim();

  if (rawBody && !["GET", "HEAD"].includes(method)) {
    try {
      JSON.parse(rawBody);
    } catch (err) {
      els.resStatus.textContent = "JSON Error";
      els.resStatus.className = "badge badge-err";
      els.resOutput.textContent = err.message;
      return;
    }
  }

  els.resStatus.textContent = "Loading...";
  els.resStatus.className = "badge badge-muted";

  try {
    const result = await callApi(method, path, rawBody || null, true);
    els.resStatus.textContent = `HTTP ${result.status}`;
    els.resStatus.className = `badge ${result.ok ? "badge-ok" : "badge-err"}`;
    els.resTime.textContent = `${result.elapsed} ms`;
    els.resOutput.textContent =
      typeof result.data === "string" ? result.data : JSON.stringify(result.data, null, 2);
  } catch (err) {
    els.resStatus.textContent = "Network Error";
    els.resStatus.className = "badge badge-err";
    els.resOutput.textContent = String(err);
  }
});

els.btnLogin.addEventListener("click", async () => {
  try {
    const res = await callApi(
      "POST",
      "/api/auth/login",
      { username: els.loginUser.value.trim(), password: els.loginPass.value },
      false
    );
    els.resStatus.textContent = `HTTP ${res.status}`;
    els.resStatus.className = `badge ${res.ok ? "badge-ok" : "badge-err"}`;
    els.resTime.textContent = `${res.elapsed} ms`;
    els.resOutput.textContent = JSON.stringify(res.data, null, 2);

    if (res.ok && res.data?.data?.token) {
      state.token = res.data.data.token;
      state.userInfo = res.data.data.user;
      localStorage.setItem("cbt_jwt_token", state.token);
      localStorage.setItem("cbt_user_info", JSON.stringify(state.userInfo));
      updateTokenUI();
    }
  } catch (err) {
    els.resOutput.textContent = String(err);
  }
});

els.btnClearToken.addEventListener("click", () => {
  state.token = "";
  state.userInfo = null;
  localStorage.removeItem("cbt_jwt_token");
  localStorage.removeItem("cbt_user_info");
  updateTokenUI();
});

document.querySelectorAll(".chip").forEach((chip) => {
  chip.addEventListener("click", () => {
    els.loginUser.value = chip.dataset.user;
    els.loginPass.value = chip.dataset.pass;
  });
});

els.presetUrl.addEventListener("change", () => {
  els.baseUrl.value = els.presetUrl.value;
});

els.searchEndpoint.addEventListener("input", (e) => {
  renderEndpoints(e.target.value);
});

els.btnSmokeTest.addEventListener("click", async () => {
  els.smokeCard.classList.remove("hidden");
  els.smokeResults.innerHTML = "";
  els.smokeSummary.textContent = "Running...";
  els.smokeSummary.className = "badge badge-muted";

  const checks = [
    { name: "GET / (API Info)", method: "GET", path: "/", auth: false, expect: 200 },
    { name: "GET /api/health (DB & RAM)", method: "GET", path: "/api/health", auth: false, expect: 200 },
    { name: "GET /api/ujian/classes/all", method: "GET", path: "/api/ujian/classes/all", auth: false, expect: 200 },
    { name: "Proteksi /api/bank-soal (tanpa token -> 401)", method: "GET", path: "/api/bank-soal", auth: false, expect: 401 },
    { name: "Proteksi /api/nilai (tanpa token -> 401)", method: "GET", path: "/api/nilai", auth: false, expect: 401 },
    { name: "Proteksi /api/proctoring (tanpa token -> 401)", method: "GET", path: "/api/proctoring", auth: false, expect: 401 }
  ];

  let passed = 0;
  for (const c of checks) {
    const row = document.createElement("div");
    row.className = "smoke-row";
    try {
      const res = await callApi(c.method, c.path, null, c.auth);
      const ok = res.status === c.expect;
      if (ok) passed++;
      row.innerHTML = `
        <span>${c.name}</span>
        <span class="badge ${ok ? "badge-ok" : "badge-err"}">${ok ? "PASS" : "FAIL"} (${res.status} • ${res.elapsed}ms)</span>
      `;
    } catch {
      row.innerHTML = `<span>${c.name}</span><span class="badge badge-err">ERROR</span>`;
    }
    els.smokeResults.appendChild(row);
  }

  els.smokeSummary.textContent = `${passed}/${checks.length} Passed`;
  els.smokeSummary.className = `badge ${passed === checks.length ? "badge-ok" : "badge-err"}`;
});

updateTokenUI();
renderEndpoints();
