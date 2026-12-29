export default {
  input: { path: '.', include: ['packages/web-app-*/src/**/*.{ts,vue}'] },
  output: {
    locales: ['de'],
    path: './l10n/locale',
    potPath: '../template.pot',
    jsonPath: '../translations.json',
    flat: false,
    linguas: false,
    locations: false
  }
}
