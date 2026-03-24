import axios from 'axios';

const API_URL = 'http://localhost:8080/api';

export default {
    async getAll() {
        const response = await axios.get(`${API_URL}/nomenclature`);
        return response.data;
    },
    async getOne(id) {
        const response = await axios.get(`${API_URL}/nomenclature/${id}`);
        return response.data;
    },
    async create(item) {
        const response = await axios.post(`${API_URL}/nomenclature`, item);
        return response.data;
    },
    async update(id, item) {
        const response = await axios.put(`${API_URL}/nomenclature/${id}`, item);
        return response.data;
    },
    async delete(id) {
        await axios.delete(`${API_URL}/nomenclature/${id}`);
    }
};