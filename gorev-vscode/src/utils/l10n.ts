import * as vscode from 'vscode';
import { readFileSync, existsSync } from 'fs';
import { join } from 'path';
import { Logger } from './logger';

/**
 * Enhanced L10n manager for Gorev VS Code extension
 * Provides robust localization with proper fallback mechanisms
 */
class L10nManager {
  private static instance: L10nManager;
  private initialized = false;
  private bundles: Map<string, Record<string, string>> = new Map();
  private currentLocale = 'en';

  // Private constructor prevents external instantiation (singleton pattern)
  private constructor() {
    // Intentionally empty - singleton initialization happens in getInstance()
  }

  public static getInstance(): L10nManager {
    if (!L10nManager.instance) {
      L10nManager.instance = new L10nManager();
    }
    return L10nManager.instance;
  }

  /**
   * Initialize the L10n system
   */
  public async initialize(context: vscode.ExtensionContext): Promise<void> {
    Logger.debug('[GOREV-L10N] 2. L10n manager initializing at:', new Date().toISOString());
    Logger.debug('[GOREV-L10N] 3. Extension path:', context.extensionPath);

    if (this.initialized) {
      Logger.debug('[GOREV-L10N] 4. Already initialized, skipping');
      return;
    }

    // Get current locale
    this.currentLocale = vscode.env.language || 'en';
    Logger.debug('[GOREV-L10N] 5. Current locale:', this.currentLocale);

    // Load bundles
    await this.loadBundles(context);

    this.initialized = true;
    Logger.debug('[GOREV-L10N] 6. L10n initialization completed');
  }

  /**
   * Load localization bundles
   */
  private async loadBundles(context: vscode.ExtensionContext): Promise<void> {
    const l10nPath = join(context.extensionPath, 'l10n');
    Logger.debug('[GOREV-L10N] 8. L10n path:', l10nPath);

    // Load English bundle (fallback)
    const enBundlePath = join(l10nPath, 'bundle.l10n.json');
    Logger.debug('[GOREV-L10N] 9. EN bundle exists:', existsSync(enBundlePath));
    if (existsSync(enBundlePath)) {
      try {
        const content = readFileSync(enBundlePath, 'utf8');
        const bundle = JSON.parse(content);
        this.bundles.set('en', bundle);
        Logger.debug('[GOREV-L10N] 10. EN bundle loaded with', Object.keys(bundle).length, 'keys');
      } catch (error) {
        Logger.debug(
          '[GOREV-L10N] 10. Failed to load English bundle:',
          error instanceof Error ? error.message : String(error)
        );
      }
    }

    // Load Turkish bundle
    const trBundlePath = join(l10nPath, 'bundle.l10n.tr.json');
    Logger.debug('[GOREV-L10N] 11. TR bundle exists:', existsSync(trBundlePath));
    if (existsSync(trBundlePath)) {
      try {
        const content = readFileSync(trBundlePath, 'utf8');
        const bundle = JSON.parse(content);
        this.bundles.set('tr', bundle);
        Logger.debug('[GOREV-L10N] 12. TR bundle loaded with', Object.keys(bundle).length, 'keys');
      } catch (error) {
        Logger.debug(
          '[GOREV-L10N] 12. Failed to load Turkish bundle:',
          error instanceof Error ? error.message : String(error)
        );
      }
    }
  }

  /**
   * Translate a key with arguments
   */
  public t(key: string, ...args: (string | number | boolean | Record<string, unknown>)[]): string {
    if (!this.initialized) {
      Logger.debug('[GOREV-L10N] 13. Manager not initialized, returning key:', key);
      return key;
    }

    Logger.debug('[GOREV-L10N] 14. Translating key:', key, 'with', args.length, 'args');
    return this.manualLookup(key, args);
  }

  /**
   * Manual bundle lookup with fallback
   */
  private manualLookup(
    key: string,
    args: (string | number | boolean | Record<string, unknown>)[]
  ): string {
    const simpleLocale = this.getSimpleLocale(this.currentLocale);
    Logger.debug('[GOREV-L10N] 15. Looking up key:', key, 'for locale:', simpleLocale);

    // Simple fallback chain: current locale → English → key
    const bundle = this.bundles.get(simpleLocale) || this.bundles.get('en');

    if (!bundle) {
      Logger.debug('[GOREV-L10N] 16. No bundle found, returning key:', key);
      return key;
    }

    const translation = this.pluralForm(bundle, key, args);
    Logger.debug('[GOREV-L10N] 17. Translation result:', translation);

    // Replace placeholders if needed
    if (args.length > 0) {
      return this.replacePlaceholders(translation, args);
    }

    return translation;
  }

  /**
   * The text of a key for the count a call gives: a bundle may carry the
   * singular of a key under the key with a `.one` suffix ("grouping.taskCount"
   * and "grouping.taskCount.one"), and a count of one takes it. Every other
   * count, a call without a count, and a bundle without the singular form
   * take the text of the key itself — which is also how the Turkish bundle
   * stays: Turkish has no plural of its own, so it carries no `.one` keys.
   */
  private pluralForm(
    bundle: Record<string, string>,
    key: string,
    args: (string | number | boolean | Record<string, unknown>)[]
  ): string {
    if (this.pluralCount(args) === 1) {
      const singular = bundle[`${key}.one`];
      if (singular !== undefined) {
        return singular;
      }
    }
    return bundle[key] || key;
  }

  /**
   * The count of a call: the `count` of a named argument when there is one,
   * else the first positional argument that is a number (the callers pass
   * counts as numbers and as numeric strings alike)
   */
  private pluralCount(
    args: (string | number | boolean | Record<string, unknown>)[]
  ): number | undefined {
    for (const arg of args) {
      if (typeof arg === 'object' && arg !== null && 'count' in arg) {
        return Number(arg.count);
      }
    }
    for (const arg of args) {
      if (typeof arg === 'number') {
        return arg;
      }
      if (typeof arg === 'string' && /^-?\d+$/.test(arg.trim())) {
        return Number(arg);
      }
    }
    return undefined;
  }

  /**
   * Replace placeholders in translation: "{0}" takes the argument at that
   * position, "{name}" the key of an object argument
   */
  private replacePlaceholders(
    text: string,
    args: (string | number | boolean | Record<string, unknown>)[]
  ): string {
    const namedArgs = args.filter(
      (arg): arg is Record<string, unknown> => typeof arg === 'object' && arg !== null
    );

    return text.replace(/\{(\w+)\}/g, (match, placeholder: string) => {
      const arg = /^\d+$/.test(placeholder)
        ? args[parseInt(placeholder, 10)]
        : namedArgs.find((named) => named[placeholder] !== undefined)?.[placeholder];
      if (arg === undefined || arg === null) {
        return match;
      }
      if (typeof arg === 'object') {
        // For object parameters, try to extract the first value
        const values = Object.values(arg);
        return values.length > 0 ? String(values[0]) : match;
      }
      return String(arg);
    });
  }

  /**
   * Get simple locale (e.g., 'tr' from 'tr-TR')
   */
  private getSimpleLocale(locale: string): string {
    return locale.split('-')[0].toLowerCase();
  }
}

// Convenience function for global use
let globalManager: L10nManager | null = null;

/**
 * Initialize global L10n manager
 */
export async function initializeL10n(context: vscode.ExtensionContext): Promise<void> {
  globalManager = L10nManager.getInstance();
  await globalManager.initialize(context);
}

/**
 * Translate a key using global manager
 */
export function t(
  key: string,
  ...args: (string | number | boolean | Record<string, unknown>)[]
): string {
  if (!globalManager) {
    Logger.warn('L10n not initialized, returning key');
    return key;
  }
  return globalManager.t(key, ...args);
}
