import axios from 'axios';

const API_URL = 'http://localhost:8080/api';

export default {
    // Номенклатура
    async getAll(config) {
        const response = await axios.get(`${API_URL}/nomenclature`, config);
        return response.data;
    },
    async getOne(id, config) {
        const response = await axios.get(`${API_URL}/nomenclature/${id}`, config);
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
    },

    // Складские операции
    async getAllWarehouse() {
        const response = await axios.get(`${API_URL}/warehouse`);
        return response.data;
    },
    async getWarehouseOperation(id) {
        const response = await axios.get(`${API_URL}/warehouse/${id}`);
        return response.data;
    },
    async createWarehouseOperation(op) {
        const response = await axios.post(`${API_URL}/warehouse`, op);
        return response.data;
    },
    async updateWarehouseOperation(id, op) {
        const response = await axios.put(`${API_URL}/warehouse/${id}`, op);
        return response.data;
    },
    async deleteWarehouseOperation(id) {
        await axios.delete(`${API_URL}/warehouse/${id}`);
    },
   async getAllStocks() {
    const response = await axios.get(`${API_URL}/warehouse/stocks`);
    return response.data;
    },
    async getOperationsByCode(code) {
        const response = await axios.get(`${API_URL}/warehouse/operations/${code}`);
        return response.data;
    }
};