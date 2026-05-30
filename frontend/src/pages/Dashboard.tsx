import { useState, useEffect, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../hooks/useAuth'
import { healthLogs, calculators, nutrition as nutritionApi } from '../lib/api'
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from 'recharts'
import type {
  HealthLog,
  BMIResponse,
  BMRResponse,
  TDEResponse,
  NutritionRecommendation,
} from '../types'

export function Dashboard() {
  const { user } = useAuth()
  const navigate = useNavigate()
  const [logs, setLogs] = useState<HealthLog[]>([])
  const [chartData, setChartData] = useState<any>(null)
  const [bmi, setBmi] = useState<BMIResponse | null>(null)
  const [bmr, setBmr] = useState<BMRResponse | null>(null)
  const [tdee, setTdee] = useState<TDEResponse | null>(null)
  const [nutrition, setNutrition] = useState<NutritionRecommendation | null>(null)
  const [weight, setWeight] = useState('')
  const [calories, setCalories] = useState('')
  const [water, setWater] = useState('')
  const [sleep, setSleep] = useState('')
  const [goal, setGoal] = useState('maintain')

  const fetchData = useCallback(async () => {
    try {
      const [logsRes, chartRes] = await Promise.all([
        healthLogs.list({ size: 10 }),
        healthLogs.chart({
          metric: 'weight_kg',
          granularity: 'day',
          from: new Date(Date.now() - 30 * 86400000).toISOString().slice(0, 10),
          to: new Date().toISOString().slice(0, 10),
        }),
      ])
      setLogs(logsRes.data.logs || logsRes.data.data || [])
      setChartData(chartRes.data)
    } catch {
      // ignore
    }
  }, [])

  const fetchCalculators = useCallback(async () => {
    try {
      const [bmiRes, bmrRes, tdeeRes] = await Promise.all([
        Promise.resolve(null),
        calculators.bmr(),
        calculators.tdee(goal),
      ])
      if (user?.height_cm && user?.weight_kg) {
        const bmiResp = await calculators.bmi(user.weight_kg, user.height_cm)
        setBmi(bmiResp.data)
      }
      setBmr(bmrRes.data)
      setTdee(tdeeRes.data)
    } catch {
      // ignore
    }
  }, [user, goal])

  const fetchNutrition = useCallback(async () => {
    try {
      const res = await nutritionApi.recommend(goal)
      setNutrition(res.data)
    } catch {
      // ignore
    }
  }, [goal])

  useEffect(() => {
    fetchData()
    fetchCalculators()
    fetchNutrition()
  }, [fetchData, fetchCalculators, fetchNutrition])

  const handleAddLog = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      await healthLogs.create({
        log_date: new Date().toISOString().slice(0, 10),
        weight_kg: weight ? parseFloat(weight) : null,
        calories_kcal: calories ? parseInt(calories) : null,
        water_ml: water ? parseInt(water) : null,
        sleep_hr: sleep ? parseFloat(sleep) : null,
      })
      setWeight('')
      setCalories('')
      setWater('')
      setSleep('')
      fetchData()
    } catch {
      // ignore
    }
  }

  const handleDeleteLog = async (id: string) => {
    try {
      await healthLogs.delete(id)
      fetchData()
    } catch {
      // ignore
    }
  }

  return (
    <div className="dashboard">
      <nav className="navbar">
        <h1>Joyita Health</h1>
        <div className="nav-right">
          <span>{user?.username}</span>
          <button onClick={() => navigate('/xray')}>X-Ray</button>
          <button onClick={() => { localStorage.removeItem('access_token'); window.location.href = '/login' }}>
            Logout
          </button>
        </div>
      </nav>

      <div className="dashboard-grid">
        <section className="card chart-card">
          <h3>Weight Trend (30 days)</h3>
          <ResponsiveContainer width="100%" height={250}>
            <LineChart data={chartData?.data?.labels?.map((l: string, i: number) => ({
              date: l,
              value: chartData.data.datasets[0]?.values[i],
            }))}>
              <CartesianGrid strokeDasharray="3 3" />
              <XAxis dataKey="date" tick={{ fontSize: 11 }} />
              <YAxis />
              <Tooltip />
              <Line type="monotone" dataKey="value" stroke="#4f46e5" strokeWidth={2} />
            </LineChart>
          </ResponsiveContainer>
        </section>

        <section className="card log-form-card">
          <h3>Add Health Log</h3>
          <form onSubmit={handleAddLog}>
            <input type="number" step="0.1" placeholder="Weight (kg)" value={weight} onChange={(e) => setWeight(e.target.value)} />
            <input type="number" placeholder="Calories" value={calories} onChange={(e) => setCalories(e.target.value)} />
            <input type="number" placeholder="Water (ml)" value={water} onChange={(e) => setWater(e.target.value)} />
            <input type="number" step="0.1" placeholder="Sleep (hrs)" value={sleep} onChange={(e) => setSleep(e.target.value)} />
            <button type="submit">Add Entry</button>
          </form>
        </section>

        <section className="card metrics-card">
          <h3>Calculators</h3>
          {bmi && (
            <div className="metric">
              <span>BMI</span>
              <strong>{bmi.bmi.toFixed(1)}</strong>
              <small>{bmi.category}</small>
            </div>
          )}
          {bmr && (
            <div className="metric">
              <span>BMR</span>
              <strong>{bmr.bmr.toFixed(0)} kcal</strong>
            </div>
          )}
          {tdee && (
            <div className="metric">
              <span>TDEE ({goal})</span>
              <strong>{tdee.tdee.toFixed(0)} kcal</strong>
            </div>
          )}
          <select value={goal} onChange={(e) => setGoal(e.target.value)}>
            <option value="maintain">Maintain</option>
            <option value="lose">Lose</option>
            <option value="gain">Gain</option>
          </select>
        </section>

        <section className="card nutrition-card">
          <h3>Nutrition</h3>
          {nutrition && (
            <>
              <div className="macro-rings">
                <div className="macro">
                  <span>Carbs</span>
                  <strong>{nutrition.macros.carbs_g.toFixed(0)}g</strong>
                </div>
                <div className="macro">
                  <span>Protein</span>
                  <strong>{nutrition.macros.protein_g.toFixed(0)}g</strong>
                </div>
                <div className="macro">
                  <span>Fat</span>
                  <strong>{nutrition.macros.fat_g.toFixed(0)}g</strong>
                </div>
              </div>
              <h4>Recipes</h4>
              {nutrition.recipes.map((r, i) => (
                <div key={i} className="recipe-card">
                  <strong>{r.name}</strong>
                  <span>{r.kcal} kcal | {r.cook_min} min</span>
                </div>
              ))}
            </>
          )}
        </section>

        <section className="card logs-table-card">
          <h3>Recent Logs</h3>
          <table>
            <thead>
              <tr>
                <th>Date</th>
                <th>Weight</th>
                <th>Calories</th>
                <th>Water</th>
                <th>Sleep</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {logs.map((log) => (
                <tr key={log.id}>
                  <td>{log.log_date}</td>
                  <td>{log.weight_kg ?? '-'}</td>
                  <td>{log.calories_kcal ?? '-'}</td>
                  <td>{log.water_ml ?? '-'}</td>
                  <td>{log.sleep_hr ?? '-'}</td>
                  <td>
                    <button className="delete-btn" onClick={() => handleDeleteLog(log.id)}>
                      Delete
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      </div>
    </div>
  )
}
