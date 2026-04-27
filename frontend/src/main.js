import { createApp } from 'vue'
import App from './App.vue'
import 'bootstrap/dist/css/bootstrap.min.css'
import 'bootstrap'
import { VueDatePicker } from '@vuepic/vue-datepicker'; // именованный импорт
import '@vuepic/vue-datepicker/dist/main.css'

const app = createApp(App)
app.component('VueDatePicker', VueDatePicker) // глобальная регистрация компонента
app.mount('#app')