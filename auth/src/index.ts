import { Hono } from 'hono'

import type { AuthType } from './lib/auth'
import auth from './routes/auth'

const app = new Hono<{ Variables: AuthType }>({
  strict: false,
})

app.get('/', (c) => {
  return c.text('Hello Hono!')
})

const routes = [auth] as const

routes.forEach((route) => {
  app.basePath('/api').route('/', route)
})

export default app