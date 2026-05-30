export interface User {
  id: string
  email: string
  username: string
  age?: number
  gender?: string
  height_cm?: number
  weight_kg?: number
  activity_level?: string
  medical_history?: Record<string, any>
  bmr_cache?: number
  dietary_restrictions?: string[]
  created_at: string
}

export interface HealthLog {
  id: string
  user_id: string
  log_date: string
  weight_kg?: number
  calories_kcal?: number
  water_ml?: number
  sleep_hr?: number
  custom_metrics?: Record<string, any>
  created_at: string
}

export interface PaginatedResponse<T> {
  data: T[]
  total: number
  page: number
  page_size: number
  aggregates?: Record<string, any>
}

export interface BMIResponse {
  bmi: number
  category: string
}

export interface BMRResponse {
  bmr: number
}

export interface Macronutrients {
  carbs_g: number
  protein_g: number
  fat_g: number
}

export interface TDEResponse {
  tdee: number
  macros: Macronutrients
}

export interface XRayJob {
  id: string
  user_id: string
  storage_path: string
  status: 'queued' | 'processing' | 'done' | 'failed'
  findings?: Record<string, any>
  bounding_boxes?: BoundingBox[]
  confidence?: number
  error_msg?: string
  created_at: string
  completed_at?: string
}

export interface BoundingBox {
  label: string
  x: number
  y: number
  width: number
  height: number
  confidence: number
}

export interface ChartData {
  labels: string[]
  datasets: Array<{ metric: string; values: number[] }>
}

export interface NutritionRecommendation {
  macros: Macronutrients
  recipes: Recipe[]
}

export interface Recipe {
  name: string
  kcal: number
  ingredients?: string[]
  cook_min: number
}
