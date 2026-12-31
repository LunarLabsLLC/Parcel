import fs from "node:fs";

export async function auditPage(page, label, problems) {
  await page.waitForTimeout(300);
  await page
    .locator('[data-live-announcer] [role="img"]')
    .first()
    .waitFor({ state: "detached", timeout: 12000 });
  if (!(await page.evaluate(() => !!globalThis.axe)))
    await page.evaluate(fs.readFileSync(new URL(import.meta.resolve("axe-core")), "utf8"));
  const issues = await page.evaluate(async () => {
    const report = await globalThis.axe.run({
      runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa"] },
    });
    return report.violations.map((v) => [v.id, v.nodes[0]?.target, v.nodes[0]?.failureSummary]);
  });
  if (["instance-invitations", "audit", "audit-retention"].includes(process.env.PARCEL_TEST_TWO_STEP))
    console.log("axe", label, issues.length, "violations");
  if (issues.length) {
    console.error(label, JSON.stringify(issues));
    problems.push(label);
  }
}
