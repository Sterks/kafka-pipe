// Back-compat shim: the dashboard singleton owns the single SSE connection.
export { useDashboard as useStream } from './dashboard'
