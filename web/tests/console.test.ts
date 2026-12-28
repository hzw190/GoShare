// @vitest-environment happy-dom
import { mount } from "@vue/test-utils";
import { expect, test, vi } from "vitest";
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import http from "node:http";
import App from "../App.vue";

// Exercise Vue components through an isolated real Go server. The test
// never binds an official subscription and has no external network calls.
test("two sessions join, approve, issue a personal key and leave", async () => {
  const dir = mkdtempSync(
    join(process.env.GOSHARE_TEST_TMP || tmpdir(), "goshare-ui-"),
  );
  const exe = join(
    dir,
    process.platform === "win32" ? "console.exe" : "console",
  );
  execFileSync("go", ["build", "-o", exe, "."], {
    cwd: join(import.meta.dirname, "../.."),
    windowsHide: true,
  });
  const server = spawn(exe, [], {
    windowsHide: true,
    env: {
      ...process.env,
      GOSHARE_DATA: join(dir, "data"),
      GOSHARE_SECURE: "0",
      GOSHARE_ADDR: "127.0.0.1:0",
    },
  });
  const sessions: Record<string, string> = {};
  let active = "owner";
  let app: ReturnType<typeof mount> | undefined;
  try {
    const [msg] = await once(server.stderr, "data");
    const url = String(msg).match(/http:\/\/127\.0\.0\.1:\d+/)?.[0];
    expect(url).toBeTruthy();
    vi.stubGlobal(
      "fetch",
      (path: string, options: any) =>
        new Promise((resolve, reject) => {
          // An unbound team would fetch the public catalog from OpenCode.
          if (path === "/api/models") {
            resolve({ ok: true, json: async () => ({ models: [] }) });
            return;
          }
          const who = active;
          const req = http.request(
            url + path,
            {
              method: "POST",
              headers: { ...options.headers, Cookie: sessions[who] || "" },
            },
            (res) => {
              const cookie = res.headers["set-cookie"]?.[0];
              if (cookie) sessions[who] = cookie.split(";")[0];
              let body = "";
              res.on("data", (c) => (body += c));
              res.on("end", () =>
                resolve({
                  ok: res.statusCode! < 300,
                  json: async () => JSON.parse(body),
                }),
              );
            },
          );
          req.on("error", reject);
          req.end(options.body);
        }),
    );
    const show = async (value: string) =>
      vi.waitFor(() => expect(app!.text()).toContain(value), { timeout: 3500 });
    const click = async (text: string) => {
      const b = app!.findAll("button").find((x) => x.text().trim() === text);
      expect(b, "missing " + text).toBeTruthy();
      await b!.trigger("click");
    };
    const submit = () => app!.get("form").trigger("submit");
    const open = async (who: string, create = true) => {
      app?.unmount();
      active = who;
      app = mount(App, { attachTo: document.body });
      if (!create) return;
      await show("示例数据");
      await click("注册");
      const fields = app.findAll("input");
      for (const [i, value] of [
        who,
        who + "@example.test",
        "testing-only-2026",
      ].entries())
        await fields[i].setValue(value);
      await submit();
      await show("欢迎使用");
    };
    await open("owner");
    await click("创建车队");
    await app!.get("input").setValue("测试小组");
    await submit();
    await show("月度额度尚未同步");
    await click("邀请");
    await click("生成邀请链接");
    await show("复制邀请码");
    const link = app!.get("textarea").element.value;
    expect(link).toContain("#join=");
    await open("member");
    await click("加入车队");
    await app!.get("input").setValue(link);
    await submit();
    await show("确认申请加入");
    await submit();
    await show("等待车主审核");
    await open("owner", false);
    await show("测试小组");
    await app!
      .findAll("button")
      .find((b) => b.text().startsWith("邀请"))!
      .trigger("click");
    await show("同意");
    await click("同意");
    await show("成员已加入");
    await click("成员");
    await show("成员数量不限");
    await open("member", false);
    await show("测试小组");
    expect(
      app!.findAll("nav button").some((b) => b.text().trim() === "邀请"),
    ).toBe(false);
    await click("API 密钥");
    await click("创建密钥");
    await app!.get("input").setValue("local");
    await submit();
    await show("复制密钥");
    expect(app!.get("textarea").element.value.startsWith("gs_")).toBe(true);
    await app!.get('[aria-label="关闭"]').trigger("click");
    await click("成员");
    await click("退出车队");
    await click("确认");
    await show("欢迎使用");
  } finally {
    app?.unmount();
    vi.unstubAllGlobals();
    if (server.exitCode === null) {
      const end = once(server, "exit");
      server.kill();
      await end;
    }
    rmSync(dir, { recursive: true, force: true, maxRetries: 5 });
  }
}, 60000);
