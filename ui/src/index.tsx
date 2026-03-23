import { Route, Router } from '@solidjs/router'
import { render } from 'solid-js/web'
import App from './App'
import './index.css'

render(
  () => (
    <Router>
      <Route path="/*all" component={App} />
    </Router>
  ),
  document.getElementById('root')!,
)
