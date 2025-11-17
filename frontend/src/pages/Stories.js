import React, { useState, useEffect } from 'react';
import { storyService } from '../services/storyService';
import { characterService } from '../services/characterService';

function Stories() {
  const [stories, setStories] = useState([]);
  const [characters, setCharacters] = useState([]);
  const [loading, setLoading] = useState(true);
  const [generating, setGenerating] = useState(false);
  const [error, setError] = useState(null);
  const [showModal, setShowModal] = useState(false);
  const [showStoryModal, setShowStoryModal] = useState(false);
  const [selectedStory, setSelectedStory] = useState(null);
  const [selectedCharacterIds, setSelectedCharacterIds] = useState([]);
  const [theme, setTheme] = useState('');

  useEffect(() => {
    loadStories();
    loadCharacters();
  }, []);

  const loadStories = async () => {
    try {
      setLoading(true);
      const data = await storyService.getAll();
      setStories(Array.isArray(data) ? data : []);
      setError(null);
    } catch (err) {
      setError('Ошибка загрузки рассказов: ' + err.message);
      setStories([]);
    } finally {
      setLoading(false);
    }
  };

  const loadCharacters = async () => {
    try {
      const data = await characterService.getAll();
      setCharacters(Array.isArray(data) ? data : []);
    } catch (err) {
      console.error('Ошибка загрузки персонажей:', err);
      setCharacters([]);
    }
  };

  const handleOpenModal = () => {
    setSelectedCharacterIds([]);
    setTheme('');
    setShowModal(true);
  };

  const handleCloseModal = () => {
    setShowModal(false);
    setSelectedCharacterIds([]);
    setTheme('');
  };

  const handleCharacterToggle = (characterId) => {
    setSelectedCharacterIds((prev) => {
      if (prev.includes(characterId)) {
        return prev.filter((id) => id !== characterId);
      } else {
        return [...prev, characterId];
      }
    });
  };

  const handleGenerate = async (e) => {
    e.preventDefault();
    if (selectedCharacterIds.length === 0) {
      alert('Выберите хотя бы одного персонажа');
      return;
    }

    try {
      setGenerating(true);
      await storyService.generate(selectedCharacterIds, theme);
      handleCloseModal();
      loadStories();
    } catch (err) {
      setError('Ошибка генерации рассказа: ' + err.message);
    } finally {
      setGenerating(false);
    }
  };

  const handleDelete = async (id) => {
    if (window.confirm('Вы уверены, что хотите удалить этот рассказ?')) {
      try {
        await storyService.delete(id);
        loadStories();
      } catch (err) {
        setError('Ошибка удаления рассказа: ' + err.message);
      }
    }
  };

  const handleViewStory = (story) => {
    setSelectedStory(story);
    setShowStoryModal(true);
  };

  if (loading) {
    return <div className="loading">Загрузка...</div>;
  }

  return (
    <div>
      <div className="page-header">
        <h2>Рассказы</h2>
        <button className="button" onClick={handleOpenModal}>
          Сгенерировать рассказ
        </button>
      </div>

      {error && <div className="error">{error}</div>}

      <div className="grid">
        {stories.map((story) => (
          <div key={story.id} className="card">
            <h3>{story.title}</h3>
            <p>
              <strong>Тема:</strong> {story.theme}
            </p>
            <p>
              <strong>Персонажи:</strong>{' '}
              {story.characters && story.characters.length > 0
                ? story.characters.map((c) => c.name).join(', ')
                : 'Нет персонажей'}
            </p>
            <div className="card-actions">
              <button
                className="button button-secondary"
                onClick={() => handleViewStory(story)}
              >
                Читать
              </button>
              <button
                className="button button-danger"
                onClick={() => handleDelete(story.id)}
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
              <h3>Сгенерировать рассказ</h3>
            </div>
            <form onSubmit={handleGenerate}>
              <div className="form-group">
                <label>Тема рассказа</label>
                <input
                  type="text"
                  value={theme}
                  onChange={(e) => setTheme(e.target.value)}
                  required
                  placeholder="Например: приключение в лесу"
                />
              </div>
              <div className="form-group">
                <label>Выберите персонажей</label>
                <div className="character-list">
                  {characters.map((character) => (
                    <label key={character.id} className="character-item">
                      <input
                        type="checkbox"
                        checked={selectedCharacterIds.includes(character.id)}
                        onChange={() => handleCharacterToggle(character.id)}
                      />
                      {character.name} ({character.gender}, {character.age} лет)
                    </label>
                  ))}
                </div>
              </div>
              <div className="modal-actions">
                <button
                  type="button"
                  className="button button-secondary"
                  onClick={handleCloseModal}
                  disabled={generating}
                >
                  Отмена
                </button>
                <button type="submit" className="button" disabled={generating}>
                  {generating ? 'Генерация...' : 'Сгенерировать'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {showStoryModal && selectedStory && (
        <div className="modal-overlay" onClick={() => setShowStoryModal(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <div className="modal-header">
              <h3>{selectedStory.title}</h3>
            </div>
            <p>
              <strong>Тема:</strong> {selectedStory.theme}
            </p>
            <p>
              <strong>Персонажи:</strong>{' '}
              {selectedStory.characters && selectedStory.characters.length > 0
                ? selectedStory.characters.map((c) => c.name).join(', ')
                : 'Нет персонажей'}
            </p>
            <div className="story-content">{selectedStory.content}</div>
            <div className="modal-actions">
              <button
                className="button"
                onClick={() => setShowStoryModal(false)}
              >
                Закрыть
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default Stories;
