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
- 各実装は最新のベストプラクティスに従うこと

## 技術スタック
- パッケージマネージャ-: pnpm(10.32.1)
- フロントエンド: React Native(SDK 54), React 19, TypeScript(5.9.2), TailwindCSS, BiomeJS(2.4.16)
- APIサーバー: Go(1.26.1), ogen
- OAuth: Google Sign-In
- データベース: PostgreSQL, Supabase
- ホスティングサービス: fly.io
- インフラ: Docker
- CI/CD: GitHub Actions, pre-commit
- GenAI: Gemini 2.5 Flash(prod), Gemini 2.5 Flash-Lite(dev)