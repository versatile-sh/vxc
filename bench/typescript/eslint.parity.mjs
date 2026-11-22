import reactHooks from 'eslint-plugin-react-hooks';
import tseslint from 'typescript-eslint';
export default tseslint.config(
  { ignores: ['dist', 'node_modules', 'scripts', '*.config.*'] },
  { files: ['src/**/*.{ts,tsx}'], extends: [tseslint.configs.base], plugins: { 'react-hooks': reactHooks },
    rules: { '@typescript-eslint/no-explicit-any': 'error', 'react-hooks/rules-of-hooks': 'error',
      eqeqeq: 'error', 'prefer-const': 'error', 'no-console': 'error', '@typescript-eslint/no-non-null-assertion': 'error',
      'no-empty': 'error', 'no-debugger': 'error', 'no-var': 'error', 'no-nested-ternary': 'error', 'no-param-reassign': 'error' } },
);
