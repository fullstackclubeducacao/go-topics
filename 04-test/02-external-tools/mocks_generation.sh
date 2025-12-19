mocks_pkg_name="mocks"
mocks_destination_dir="./pkg/mocks"
mkdir -p ${mocks_destination_dir}
mockgen -package=${mocks_pkg_name} -typed -source=./pkg/domain/pessoa_repository.go -destination=${mocks_destination_dir}/pessoa_repository.go