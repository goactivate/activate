// SPDX-License-Identifier: Apache-2.0
// What the end-to-end tests and the server they run against agree on.

// Ports of its own, so that an Activate somebody has running (the interface on 8080, the development server on 18081,
// the KMS port on 1688) is never the one under test.
export const PORT = Number(process.env.E2E_PORT ?? 19080);
export const KMS_PORT = Number(process.env.E2E_KMS_PORT ?? 19688);
export const ADDRESS = `http://127.0.0.1:${PORT}`;
export const KMS_ADDRESS = `127.0.0.1:${KMS_PORT}`;

// A test that needs a server to itself (starting over deletes every machine the others read) starts one on ports of
// its own, these plus its place among the tests running at once.
export const OWN_SERVERS = PORT + 50;
export const OWN_KMS = KMS_PORT + 50;

// The products the machines ask for, by SKU ID, as the product database has them.
export const PRODUCTS = {
  windowsPro: { sku: "2de67392-b7a7-462a-b1ca-108dd189f588", name: "Windows 10/11 Pro" },
  windowsEnterprise: { sku: "73111121-5638-40f6-bc11-f1d7b0d64300", name: "Windows 10/11 Enterprise" },
  officeProPlus2021: { sku: "fbdb3e18-a8ef-4fb3-9183-dffd60bd0984", name: "Office LTSC Professional Plus 2021" },
} as const;

// The machines the shared server has heard from before any test runs (global-setup.ts), each with its ID, so that the
// same machine can ask again.
export const MACHINES = {
  // A desk machine with Windows and Office.
  desk: { name: "FRONT-DESK", id: "1e1c2a3b-0000-4000-8000-000000000001" },
  // A machine whose clock is five hours behind, which Activate answers anyway.
  late: { name: "LAB-PC-07", id: "1e1c2a3b-0000-4000-8000-000000000007" },
  // An everyday machine with Windows alone.
  plain: { name: "ACCT-LT-12", id: "1e1c2a3b-0000-4000-8000-000000000012" },
} as const;
