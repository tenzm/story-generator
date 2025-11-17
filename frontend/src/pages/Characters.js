import React, { useState, useEffect } from 'react';
import { characterService } from '../services/characterService';

function Characters() {
  const [characters, setCharacters] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [showModal, setShowModal] = useState(false);
  const [editingCharacter, setEditingCharacter] = useState(null);
  const [formData, setFormData] = useState({
    name: '',
    gender: '',
    age: '',
    description: '',
  });

  useEffect(() => {
    loadCharacters();
  }, []);

  const loadCharacters = async () => {
    try {
      setLoading(true);
      const data = await characterService.getAll();
      setCharacters(Array.isArray(data) ? data : []);
      setError(null);
    } catch (err) {
      setError('Ошибка загрузки персонажей: ' + err.message);
      setCharacters([]);
    } finally {
      setLoading(false);
    }
  };

  const handleOpenModal = (character = null) => {
    if (character) {
      setEditingCharacter(character);
      setFormData({
        name: character.name,
        gender: character.gender,
        age: character.age,
        description: character.description,
      });
    } else {
      setEditingCharacter(null);
      setFormData({
        name: '',
        gender: '',
        age: '',
        description: '',
      });
    }
    setShowModal(true);
  };

  const handleCloseModal = () => {
    setShowModal(false);
    setEditingCharacter(null);
    setFormData({
      name: '',
      gender: '',
      age: '',
      description: '',
    });
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    try {
      if (editingCharacter) {
        await characterService.update(editingCharacter.id, {
          ...formData,
          age: parseInt(formData.age),
        });
      } else {
        await characterService.create({
          ...formData,
          age: parseInt(formData.age),
        });
      }
      handleCloseModal();
      loadCharacters();
    } catch (err) {
      setError('Ошибка сохранения персонажа: ' + err.message);
    }
  };

  const handleDelete = async (id) => {
    if (window.confirm('Вы уверены, что хотите удалить этого персонажа?')) {
      try {
        await characterService.delete(id);
        loadCharacters();
      } catch (err) {
        setError('Ошибка удаления персонажа: ' + err.message);
      }
    }
  };

  const handleInputChange = (e) => {
    const { name, value } = e.target;
    setFormData((prev) => ({
      ...prev,
      [name]: value,
    }));
  };

  if (loading) {
    return <div className="loading">Загрузка...</div>;
  }

  return (
    <div>
      <div className="page-header">
        <h2>Персонажи</h2>
        <button className="button" onClick={() => handleOpenModal()}>
          Добавить персонажа
        </button>
      </div>

      {error && <div className="error">{error}</div>}

      <div className="grid">
        {characters.map((character) => (
          <div key={character.id} className="card">
            <h3>{character.name}</h3>
            <p>
              <strong>Пол:</strong> {character.gender}
            </p>
            <p>
              <strong>Возраст:</strong> {character.age}
            </p>
            <p>
              <strong>Описание:</strong> {character.description}
            </p>
            <div className="card-actions">
              <button
                className="button button-secondary"
                onClick={() => handleOpenModal(character)}
              >
                Изменить
              </button>
              <button
                className="button button-danger"
                onClick={() => handleDelete(character.id)}
              >
                Удалить
              </button>
            </div>
          </div>
        ))}
      </div>

      {showModal && (
        <div className="modal-overlay" onClick={handleCloseModal}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <div className="modal-header">
              <h3>
                {editingCharacter ? 'Редактировать персонажа' : 'Добавить персонажа'}
              </h3>
            </div>
            <form onSubmit={handleSubmit}>
              <div className="form-group">
                <label>Имя</label>
                <input
                  type="text"
                  name="name"
                  value={formData.name}
                  onChange={handleInputChange}
                  required
                />
              </div>
              <div className="form-group">
                <label>Пол</label>
                <select
                  name="gender"
                  value={formData.gender}
                  onChange={handleInputChange}
                  required
                >
                  <option value="">Выберите пол</option>
                  <option value="мужской">Мужской</option>
                  <option value="женский">Женский</option>
                </select>
              </div>
              <div className="form-group">
                <label>Возраст</label>
                <input
                  type="number"
                  name="age"
                  value={formData.age}
                  onChange={handleInputChange}
                  required
                  min="0"
                />
              </div>
              <div className="form-group">
                <label>Описание</label>
                <textarea
                  name="description"
                  value={formData.description}
                  onChange={handleInputChange}
                  required
                />
              </div>
              <div className="modal-actions">
                <button
                  type="button"
                  className="button button-secondary"
                  onClick={handleCloseModal}
                >
                  Отмена
                </button>
                <button type="submit" className="button">
                  Сохранить
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}

export default Characters;
