let lastQuotaExceeded = null;

setInterval(async function () {
  const t = await fetch("http://localhost:8080/api/test15").then((res) =>
    res.json()
  );
  if (t.quota_get_result !== "-1") {
    lastQuotaExceeded = null;
    console.log(t);
  } else {
    if (!lastQuotaExceeded) {
      lastQuotaExceeded = new Date();
      console.log(
        `Quota exceeded at ${lastQuotaExceeded.toISOString()} for path ${
          t.path
        }`
      );
    }
  }
}, 700);
