import { Calculator } from './features/calculator/Calculator'

export function App() {
  return (
    <>
      <header>
        <h1>Calculator</h1>
      </header>
      <main>
        <Calculator />
      </main>
      <footer>
        <p>Results show up to 15 significant digits.</p>
      </footer>
    </>
  )
}
