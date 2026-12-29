import openCloudConfig from '@opencloud-eu/eslint-config'

export default [
  { ignores: ['packages/*/dist/**', 'packages/*/.__mf__temp/**'] },
  ...openCloudConfig
]
