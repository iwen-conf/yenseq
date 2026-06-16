import path from 'path'
import { defineConfig, type UserConfigExport } from '@tarojs/cli'
import devConfig from './dev'
import prodConfig from './prod'

export default defineConfig<'webpack5'>(async (merge, { command }) => {
  const target = process.env.TARO_ENV
  const isH5 = target === 'h5'
  const config: UserConfigExport<'webpack5'> = {
    projectName: 'cloudpsi-miniapp',
    date: '2026-06-12',
    designWidth: 750,
    deviceRatio: {
      640: 2.34 / 2,
      750: 1,
      828: 1.81 / 2,
    },
    sourceRoot: 'src',
    outputRoot: isH5 ? 'dist/h5' : 'dist/build/mp-weixin',
    plugins: [],
    framework: 'react',
    compiler: {
      type: 'webpack5',
      prebundle: {
        enable: false,
      },
    },
    alias: {
      '@': path.resolve(__dirname, '..', 'src'),
    },
    defineConstants: {
      'process.env.TARO_APP_CLOUDPSI_API_BASE_URL': JSON.stringify(process.env.TARO_APP_CLOUDPSI_API_BASE_URL || process.env.VITE_CLOUDPSI_API_BASE_URL || ''),
      'process.env.VITE_CLOUDPSI_API_BASE_URL': JSON.stringify(process.env.VITE_CLOUDPSI_API_BASE_URL || process.env.TARO_APP_CLOUDPSI_API_BASE_URL || ''),
    },
    copy: {
      patterns: isH5 ? [] : [
        { from: 'project.config.json', to: 'dist/build/mp-weixin/project.config.json' },
      ],
      options: {},
    },
    mini: {
      postcss: {
        pxtransform: {
          enable: true,
          config: {},
        },
        url: {
          enable: true,
          config: {
            limit: 1024,
          },
        },
        cssModules: {
          enable: false,
        },
      },
    },
    h5: {
      publicPath: '/',
      staticDirectory: 'static',
      postcss: {
        autoprefixer: {
          enable: true,
          config: {},
        },
        cssModules: {
          enable: false,
        },
      },
    },
  }

  return merge({}, config, command === 'build' ? prodConfig : devConfig)
})
