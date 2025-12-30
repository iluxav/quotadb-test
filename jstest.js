let lastQuotaExceeded = null;

for (let i = 0; i < 100; i++) {
  const t = await fetch("http://localhost:8080/api/test101").then((res) =>
    res.json()
  );
  if (t.quota_get_result !== "-1") {
    lastQuotaExceeded = null;
    console.log(t.quota_get_result);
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
}
