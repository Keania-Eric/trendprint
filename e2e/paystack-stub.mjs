import http from "node:http";

const last = { reference: "", amount: 0, email: "" };

const server = http.createServer((req, res) => {
  const chunks = [];
  req.on("data", (c) => chunks.push(c));
  req.on("end", () => {
    const body = Buffer.concat(chunks).toString("utf8");
    if (req.method === "GET" && req.url === "/last") {
      res.writeHead(200, { "content-type": "application/json" });
      res.end(JSON.stringify(last));
      return;
    }
    if (req.method === "POST" && req.url === "/transaction/initialize") {
      const data = JSON.parse(body || "{}");
      last.reference = data.reference || "";
      last.amount = data.amount || 0;
      last.email = data.email || "";
      res.writeHead(200, { "content-type": "application/json" });
      res.end(JSON.stringify({
        status: true,
        message: "Authorization URL created",
        data: {
          authorization_url: `https://checkout.paystack.com/e2e?reference=${encodeURIComponent(last.reference)}`,
          access_code: "e2e",
          reference: last.reference,
        },
      }));
      return;
    }
    if (req.method === "GET" && req.url.startsWith("/transaction/verify/")) {
      res.writeHead(200, { "content-type": "application/json" });
      res.end(JSON.stringify({
        status: true,
        message: "Verification successful",
        data: { status: "success", amount: last.amount, currency: "NGN", reference: last.reference },
      }));
      return;
    }
    res.writeHead(404);
    res.end("not found");
  });
});

server.listen(9099, "127.0.0.1");
