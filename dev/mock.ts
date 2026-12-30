// Stands in for Entra ID, the AI providers, bexio and the exchange rate feed, so Spesr runs on a laptop without any of them
import { createHash, generateKeyPairSync, randomUUID, sign } from "node:crypto";
import { createServer, type IncomingMessage } from "node:http";

const port = Number(process.env.MOCK_PORT ?? 9100);
const issuer = `http://localhost:${port}/entra`;
const tenantId = "11111111-1111-4111-8111-111111111111";
const clientId = "spesr-dev";
const tokenLifetime = 3600;

// The keys double as refresh tokens, so tests get a token without a browser
const people: Record<
  string,
  { name: string; email: string; objectId: string; roles?: string[] }
> = {
  anna: {
    name: "Anna Muster",
    email: "anna.muster@example.com",
    objectId: "anna-object-id",
  },
  ben: {
    name: "Ben Beispiel",
    email: "ben.beispiel@example.com",
    objectId: "ben-object-id",
  },
  fiona: {
    name: "Fiona Finanz",
    email: "fiona.finanz@example.com",
    objectId: "fiona-object-id",
    roles: ["Spesr.Finance"],
  },
};

// A new key on every start is fine, as the backend fetches the keys again when it meets an unknown one
const { privateKey, publicKey } = generateKeyPairSync("rsa", {
  modulusLength: 2048,
});
const keyId = randomUUID();

const base64url = (value: unknown) =>
  Buffer.from(JSON.stringify(value)).toString("base64url");

function jwt(claims: Record<string, unknown>) {
  const now = Math.floor(Date.now() / 1000);
  const head = base64url({ alg: "RS256", typ: "JWT", kid: keyId });
  const body = base64url({
    iss: issuer,
    aud: clientId,
    iat: now,
    exp: now + tokenLifetime,
    tid: tenantId,
    ver: "2.0",
    ...claims,
  });
  return `${head}.${body}.${sign("RSA-SHA256", Buffer.from(`${head}.${body}`), privateKey).toString("base64url")}`;
}

function tokens(key: string) {
  const { name, email, objectId, roles } = people[key];
  const claims = {
    sub: objectId,
    oid: objectId,
    name,
    preferred_username: email,
    roles,
  };
  return {
    token_type: "Bearer",
    expires_in: tokenLifetime,
    scope: "openid profile email offline_access access_as_user",
    access_token: jwt({ ...claims, scp: "access_as_user" }),
    id_token: jwt(claims),
    refresh_token: key,
  };
}

// Drawn portraits stand in for the profile pictures, and Ben has none
const portraits: Record<string, string> = {
  "anna-object-id": "#8a4b2f",
  "fiona-object-id": "#2f5d8a",
};
const portrait = (shirt: string) =>
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 96 96"><rect width="96" height="96" fill="#9cc5e8"/><circle cx="48" cy="38" r="18" fill="#f3d3b8"/><path d="M12 96a36 34 0 0 1 72 0z" fill="${shirt}"/></svg>`;

async function readBody(request: IncomingMessage) {
  const chunks: Buffer[] = [];
  for await (const chunk of request) chunks.push(chunk);
  return Buffer.concat(chunks).toString();
}

// Every receipt is today's lunch in Germany, so the form has a currency to convert and the month is still open
async function readReceipt(schema: any) {
  await new Promise((resolve) => setTimeout(resolve, 1000));
  const types: string[] = schema.properties.expense_type.anyOf[0].enum;
  return JSON.stringify({
    is_receipt: true,
    date: new Date().toLocaleDateString("de-CH"),
    amount: 42.5,
    currency: "EUR",
    expense_type:
      types.find((type) => /meal|food|essen|verpflegung/i.test(type)) ??
      types[0],
    description: "Café Central, lunch",
  });
}

function rates(day: string) {
  const date = `${day.slice(6, 8)}.${day.slice(4, 6)}.${day.slice(0, 4)}`;
  const rate = (currency: string, chf: string) =>
    `<devise code="${currency.slice(-3).toLowerCase()}"><waehrung>${currency}</waehrung><kurs>${chf}</kurs></devise>`;
  return `<?xml version="1.0" encoding="UTF-8"?><wechselkurse><datum>${date}</datum>${rate("1 EUR", "0.94")}${rate("1 USD", "0.81")}${rate("1 GBP", "1.08")}${rate("100 JPY", "0.55")}</wechselkurse>`;
}

// Other websites must not get at the tokens, neither directly nor through a domain of theirs that points to this machine
const isLocal = (origin?: string) =>
  /^http:\/\/localhost(:\d+)?$/.test(origin ?? "");

createServer(async (request, response) => {
  if (!isLocal(`http://${request.headers.host}`))
    return response.writeHead(403).end();

  const { origin } = request.headers;
  const url = new URL(request.url!, issuer);
  const send = (body: string, type: string, status = 200) =>
    response
      .writeHead(status, {
        "Content-Type": type,
        ...(isLocal(origin) && { "Access-Control-Allow-Origin": origin }),
        "Access-Control-Allow-Headers": "Authorization",
      })
      .end(body);
  const json = (body: unknown, status?: number) =>
    send(JSON.stringify(body), "application/json", status);

  if (request.method === "OPTIONS") return send("", "text/plain");

  switch (url.pathname) {
    case "/entra/.well-known/openid-configuration":
      return json({
        issuer,
        authorization_endpoint: `${issuer}/authorize`,
        token_endpoint: `${issuer}/token`,
        jwks_uri: `${issuer}/keys`,
        id_token_signing_alg_values_supported: ["RS256"],
      });

    case "/entra/keys":
      return json({
        keys: [
          {
            ...publicKey.export({ format: "jwk" }),
            kid: keyId,
            use: "sig",
            alg: "RS256",
          },
        ],
      });

    case "/entra/authorize": {
      // Without a person in the URL yet, this is the page to pick one
      const key = url.searchParams.get("person");
      if (!key) {
        const links = Object.entries(people).map(([key, { name, roles }]) => {
          url.searchParams.set("person", key);
          return `<p><a href="${url.href.replaceAll("&", "&amp;")}">${name}${roles ? " (finance)" : ""}</a></p>`;
        });
        return send(
          `<!doctype html><meta name="viewport" content="width=device-width"><title>Sign in</title><body style="font-family:sans-serif;padding:2rem"><h1>Sign in as</h1>${links.join("")}`,
          "text/html; charset=utf-8",
        );
      }
      const target = new URL(url.searchParams.get("redirect_uri")!);
      target.searchParams.set("state", url.searchParams.get("state")!);
      target.searchParams.set(
        "code",
        base64url({ key, challenge: url.searchParams.get("code_challenge") }),
      );
      return response.writeHead(302, { Location: target.href }).end();
    }

    case "/entra/token": {
      const form = new URLSearchParams(await readBody(request));
      if (form.get("grant_type") === "authorization_code") {
        const { key, challenge } = JSON.parse(
          Buffer.from(form.get("code")!, "base64url").toString(),
        );
        const verifier = createHash("sha256").update(
          form.get("code_verifier")!,
        );
        if (verifier.digest("base64url") === challenge)
          return json(tokens(key));
      } else if (people[form.get("refresh_token")!]) {
        // Microsoft Graph takes only tokens of its own
        if (form.get("scope")?.endsWith("/ProfilePhoto.Read.All"))
          return json({ access_token: form.get("refresh_token") });
        return json(tokens(form.get("refresh_token")!));
      }
      return json({ error: "invalid_grant" }, 400);
    }

    case "/anthropic/v1/messages": {
      const { model, output_config } = JSON.parse(await readBody(request));
      return json({
        id: "msg_mock",
        type: "message",
        role: "assistant",
        model,
        stop_reason: "end_turn",
        content: [
          {
            type: "text",
            text: await readReceipt(output_config.format.schema),
          },
        ],
        usage: { input_tokens: 1500, output_tokens: 60 },
      });
    }

    case "/openai/chat/completions": {
      const { response_format } = JSON.parse(await readBody(request));
      const content = await readReceipt(response_format.json_schema.schema);
      return json({
        choices: [{ message: { content }, finish_reason: "stop" }],
        usage: { prompt_tokens: 1500, completion_tokens: 60 },
      });
    }

    // Nobody has to sign in to bexio here, so it returns right away
    case "/bexio/protocol/openid-connect/auth": {
      const target = new URL(url.searchParams.get("redirect_uri")!);
      target.searchParams.set("state", url.searchParams.get("state")!);
      target.searchParams.set("code", url.searchParams.get("code_challenge")!);
      return response.writeHead(302, { Location: target.href }).end();
    }

    case "/bexio/protocol/openid-connect/token": {
      const form = new URLSearchParams(await readBody(request));
      const challenge = createHash("sha256")
        .update(form.get("code_verifier") ?? "")
        .digest("base64url");
      if (
        form.get("grant_type") === "authorization_code" &&
        form.get("code") !== challenge
      )
        return json({ error: "invalid_grant" }, 400);
      return json({
        token_type: "Bearer",
        expires_in: tokenLifetime,
        access_token: "bexio",
        refresh_token: "bexio",
      });
    }

    // The last contact is a supplier, which is in another group than the customers
    case "/bexio/2.0/contact":
      return json([
        {
          id: 1,
          contact_type_id: 1,
          name_1: "Example Ltd",
          contact_group_ids: "2",
        },
        {
          id: 2,
          contact_type_id: 1,
          name_1: "Alpenblick AG",
          name_2: "Bern",
          contact_group_ids: "1,2",
        },
        {
          id: 3,
          contact_type_id: 2,
          name_1: "Muster",
          name_2: "Petra",
          contact_group_ids: "2",
        },
        {
          id: 4,
          contact_type_id: 1,
          name_1: "Paper Supplies",
          contact_group_ids: "1",
        },
      ]);

    case "/rates":
      return send(rates(url.searchParams.get("d")!), "application/xml");

    default: {
      const photo = url.pathname.match(
        /^\/v1\.0\/users\/(.+)\/photos\/96x96\/\$value$/,
      );
      if (photo && portraits[photo[1]])
        return send(portrait(portraits[photo[1]]), "image/svg+xml");
      return json({ error: "not found" }, 404);
    }
  }
}).listen(port, () =>
  console.log(`Mock listens on ${issuer.replace("/entra", "")}`),
);
