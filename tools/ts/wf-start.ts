// Start a maintenance workflow. Usage: API_URL=http://localhost:8080 node wf-start.ts BackupPostgres
const api: string = process.env.API_URL ?? "http://localhost:8080";
const name: string = process.argv[2] ?? "BackupPostgres";

const res = await fetch(`${api}/v1/workflows/${name}/start`, { method: "POST" });
const body: { workflow_id?: string; run_id?: string; error?: string } = await res.json();
if (!res.ok) {
  console.error(`failed: ${body.error}`);
  process.exit(1);
}
console.log(`started ${name}: workflow_id=${body.workflow_id} run_id=${body.run_id}`);
