/**
 * Test Fixtures Index
 *
 * Exports all test fixtures for E2E testing.
 */

export { ServerManager, getGlobalServerManager, defaultServerConfig, type ServerConfig } from './server-manager';
export { DataSeeder, type Project, type Task, type SeedConfig, type SeedResult } from './data-seeder';
export {
  TestWorkspace,
  API_URL,
  LANGUAGE,
  type ApiTask,
  type ApiTemplate,
} from './test-workspace';
