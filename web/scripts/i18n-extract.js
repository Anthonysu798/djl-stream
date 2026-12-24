/* eslint-disable @typescript-eslint/no-require-imports */
/* eslint-disable no-continue */
/* eslint-disable no-restricted-syntax */
const fs = require('fs');
const path = require('path');
const glob = require('glob');
const parser = require('@babel/parser');
const traverse = require('@babel/traverse').default;

const TRANSLATIONS_PATH = path.join(process.cwd(), 'i18n/en/translation.json');

function getDotPath(node) {
  // Localization.Section[name] names no single key.
  if (node.type === 'MemberExpression' && !(node.computed && node.property.type === 'Identifier')) {
    const objectPath = getDotPath(node.object);
    const prop = node.property.name || node.property.value;

    if (objectPath !== null && prop) {
      return objectPath ? `${objectPath}.${prop}` : prop;
    }
  } else if (node.type === 'Identifier' && node.name === 'Localization') {
    return '';
  }
  return null;
}

function sortObjectKeys(obj) {
  if (Array.isArray(obj)) {
    return obj.map(sortObjectKeys);
  }

  if (obj !== null && typeof obj === 'object') {
    return Object.keys(obj)
      .sort()
      .reduce((acc, key) => ({ ...acc, [key]: sortObjectKeys(obj[key]) }), {});
  }

  return obj;
}

function scanTranslationKeys() {
  const files = glob.sync('**/*.{ts,tsx,js,jsx}', {
    ignore: [
      'node_modules/**',
      '.next/**',
      'out/**',
      'storybook-static/**',
      'coverage/**',
      '.storybook/**',
    ],
  });

  const results = {};

  for (const file of files) {
    const source = fs.readFileSync(file, 'utf8');

    let ast;
    try {
      ast = parser.parse(source, {
        sourceType: 'module',
        plugins: ['jsx', 'typescript'],
      });
    } catch (e) {
      console.warn(`[parse error] ${file}: ${e.message}`);
      continue;
    }

    traverse(ast, {
      JSXElement(p) {
        const opening = p.node.openingElement;
        const tagName = opening.name;

        if (tagName.type !== 'JSXIdentifier' || tagName.name !== 'Translation') return;

        let key = null;
        let defaultText = null;

        for (const attr of opening.attributes) {
          if (attr.type !== 'JSXAttribute') continue;

          const attrName = attr.name.name;
          const { value } = attr;

          if (!value) continue;

          if (attrName === 'translationKey') {
            if (value.expression) {
              const dotPath = getDotPath(value.expression);
              if (dotPath) {
                key = dotPath;
              }
            } else if (value.type === 'StringLiteral') {
              key = value.value;
            }
          }

          if (attrName === 'defaultText' && value.type === 'StringLiteral') {
            defaultText = value.value;
          }
        }

        if (key) {
          if (defaultText) results[key] = defaultText;
        }
      },

      CallExpression(p) {
        const { node } = p;

        // Check if this is a call to t() function
        if (node.callee.type !== 'Identifier' || node.callee.name !== 't') return;

        // Check if the first argument is a Localization key
        if (node.arguments.length === 0) return;

        const firstArg = node.arguments[0];
        let key = null;

        // Handle t(Localization.Frontend.NameChangeModal.placeholder)
        if (firstArg.type === 'MemberExpression') {
          const dotPath = getDotPath(firstArg);
          if (dotPath) {
            key = dotPath;
          }
        }
        // Handle t("some.string.key") - but only if it looks like a translation key
        else if (firstArg.type === 'StringLiteral') {
          const { value } = firstArg;
          // Only include string literals that follow our translation key pattern:
          // - Must have dots for hierarchy (e.g., Frontend.Component.key)
          // - Must start with a capital letter (namespace convention)
          // - Must not contain spaces (translation keys shouldn't have spaces)
          // - Must not be common JS patterns like prototype methods
          if (
            value.includes('.') &&
            /^[A-Z][a-zA-Z0-9]*\./.test(value) &&
            !value.includes(' ') &&
            !value.includes('prototype') &&
            !value.includes('()') &&
            value.split('.').length >= 2 &&
            value.split('.').length <= 5
          ) {
            // Reasonable depth for translation keys
            key = value;
          }
        }

        // A t() call carries no default text, so there is nothing to add. Its
        // English text goes into the translation file by hand.
        if (key && !results[key]) {
          console.log(`[i18n] Found t() call with key: ${key} in ${file}`);
        }
      },
    });
  }

  return results;
}

// Recursively sets a nested value using a dot-notated key
function setNestedKey(obj, keyPath, value) {
  const keys = keyPath.split('.');
  let current = obj;

  keys.forEach((key, index) => {
    if (index === keys.length - 1) {
      current[key] = value;
    } else {
      if (!current[key] || typeof current[key] !== 'object') {
        current[key] = {};
      }
      current = current[key];
    }
  });
}

// Deep merge of two objects
function mergeDeep(target, source) {
  const output = { ...target };
  for (const key of Object.keys(source)) {
    if (source[key] && typeof source[key] === 'object' && !Array.isArray(source[key])) {
      output[key] = mergeDeep(output[key] || {}, source[key]);
    } else {
      output[key] = source[key];
    }
  }
  return output;
}

function updateTranslationFile(flatTranslations) {
  let existing = {};

  if (fs.existsSync(TRANSLATIONS_PATH)) {
    existing = JSON.parse(fs.readFileSync(TRANSLATIONS_PATH, 'utf8'));
  }

  let changed = false;
  let newNestedTranslations = {};

  for (const [flatKey, value] of Object.entries(flatTranslations)) {
    const tempObj = {};
    setNestedKey(tempObj, flatKey, value);

    // Detect if this key is already present
    const flatKeyParts = flatKey.split('.');
    const alreadyExists = flatKeyParts.reduce((acc, part) => acc && acc[part], existing);

    if (!alreadyExists) {
      newNestedTranslations = mergeDeep(newNestedTranslations, tempObj);
      changed = true;
      console.log(`[i18n] Added: ${flatKey}`);
    }
  }

  if (changed) {
    const merged = sortObjectKeys(mergeDeep(existing, newNestedTranslations));
    fs.writeFileSync(TRANSLATIONS_PATH, `${JSON.stringify(merged, null, '\t')}\n`);
    console.log(`[i18n] Updated ${TRANSLATIONS_PATH}`);
  } else {
    console.log('[i18n] No new keys to add.');
  }
}

const extracted = scanTranslationKeys();
updateTranslationFile(extracted);
