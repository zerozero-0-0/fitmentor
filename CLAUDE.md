## Fitmentor

## このプロジェクトについて
筋トレの管理をするためのアプリ
以下の機能を搭載している
- トレーニングの記録
- カレンダーによるトレーニングの確認機能
- Geminiを利用したコーチング機能

## 前提
- iOS 26.5のiPhone16で動作確認を行う
- なるべくCLI的な手続きをする(例: マイグレーションファイルを`touch`で生成するのではなく、コマンドで作成する)

## 技術スタック
- パッケージマネージャ-: pnpm
- フロントエンド: React Native(SDK 54), React 19, TypeScript, TailwindCSS, BiomeJS
- APIサーバー: Go, ogen
- OAuth: Google Sign-In
- データベース: PostgreSQL, Supabase
- ホスティングサービス: fly.io
- インフラ: Docker
- CI/CD: GitHub Actions, pre-commit
- GenAI: Gemini 2.5 Flash(prod), Gemini 2.5 Flash-Lite(dev)